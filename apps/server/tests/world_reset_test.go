package tests_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/iwwwanow/garden/apps/server/config"
)

func TestDevResetReconcilesWorldAfterRestart(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)

	aliceToken := registerAndLogin(t, srv.URL, "alice")
	testUserToken := loginUser(t, srv.URL, "test-user", "test-user")
	conn, _, snap := connectWS(t, srv.URL, testUserToken, "")
	_ = conn
	target := findFlowerByPos(t, snap, -3, -2)
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(target.UserFlowerID)+"/water", testUserToken, nil)
	requireStatus(t, resp, http.StatusOK, data)

	// Existing dev reset is unchanged: clears users and tick_runs, leaves world.db untouched.
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/reset", aliceToken, nil)
	requireStatus(t, resp, http.StatusOK, data)
	if !stringsContains(string(data), `"status":"ok"`) || !stringsContains(string(data), `"note":"all user data cleared"`) {
		t.Fatalf("unexpected dev reset body: %s", data)
	}
	var usersCount, ticksCount, worldCount int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&usersCount); err != nil || usersCount != 0 {
		t.Fatalf("users after dev reset: %d err=%v", usersCount, err)
	}
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM tick_runs`).Scan(&ticksCount); err != nil || ticksCount != 0 {
		t.Fatalf("tick_runs after dev reset: %d err=%v", ticksCount, err)
	}
	if err := app.WorldDB.QueryRow(`SELECT COUNT(*) FROM world_flowers`).Scan(&worldCount); err != nil || worldCount != 6 {
		t.Fatalf("world_flowers after dev reset: %d err=%v", worldCount, err)
	}
	stopApp(srv, app)

	// Restart recreates test-user and reconciles world.db with the fresh garden.
	srv2, app2 := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv2, app2)
	newToken := loginUser(t, srv2.URL, "test-user", "test-user")
	_, _, snap2 := connectWS(t, srv2.URL, newToken, "")
	if snap2.Owner != "test-user" || len(snap2.Flowers) != 6 {
		t.Fatalf("reconciled snapshot: %+v", snap2)
	}
	var testedID int
	if err := app2.DB.QueryRow(`SELECT id FROM users WHERE username = 'test-user'`).Scan(&testedID); err != nil {
		t.Fatalf("test-user id: %v", err)
	}
	var flowersCount, placementsCount, orphans, missing int
	_ = app2.DB.QueryRow(`SELECT COUNT(*) FROM user_flowers WHERE user_id = ?`, testedID).Scan(&flowersCount)
	_ = app2.WorldDB.QueryRow(`SELECT COUNT(*) FROM world_flowers`).Scan(&placementsCount)
	_ = app2.WorldDB.QueryRow(`SELECT COUNT(*) FROM world_flowers wf LEFT JOIN user_flowers uf ON uf.id = wf.user_flower_id WHERE uf.id IS NULL`).Scan(&orphans)
	_ = app2.DB.QueryRow(`SELECT COUNT(*) FROM user_flowers uf LEFT JOIN world_flowers wf ON wf.user_flower_id = uf.id WHERE uf.user_id = ? AND wf.id IS NULL`, testedID).Scan(&missing)
	if flowersCount != 6 || placementsCount != 6 || orphans != 0 || missing != 0 {
		t.Fatalf("reconcile counts: flowers=%d placements=%d orphans=%d missing=%d", flowersCount, placementsCount, orphans, missing)
	}
}

func TestStartupReconcilesExistingTestUserWithoutReset(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	conn, _, snap := connectWS(t, srv.URL, token, "")
	_ = conn
	watered := findFlowerByPos(t, snap, -3, -2)
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(watered.UserFlowerID)+"/water", token, nil)
	requireStatus(t, resp, http.StatusOK, data)
	target := findFlowerByPos(t, snap, 3, -2)
	// Simulate uninitialized meta and a missing placement.
	if _, err := app.WorldDB.Exec(`UPDATE world_meta SET value = '0' WHERE key = 'initialized'`); err != nil {
		t.Fatalf("reset meta: %v", err)
	}
	if _, err := app.WorldDB.Exec(`DELETE FROM world_flowers WHERE user_flower_id = ?`, target.UserFlowerID); err != nil {
		t.Fatalf("delete placement: %v", err)
	}
	revisionBefore := snap.Revision
	stopApp(srv, app)

	srv2, app2 := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv2, app2)
	token2 := loginUser(t, srv2.URL, "test-user", "test-user")
	_, _, snap2 := connectWS(t, srv2.URL, token2, "")
	if len(snap2.Flowers) != 6 {
		t.Fatalf("existing test-user garden must not reset, got %d flowers", len(snap2.Flowers))
	}
	if got := findFlowerByPos(t, snap2, -3, -2).State; got != "watered" {
		t.Fatalf("watered state lost when initialized != 1: %q", got)
	}
	// The flower with missing placement must be present again with a placement.
	foundTarget := false
	for _, f := range snap2.Flowers {
		if f.UserFlowerID == target.UserFlowerID {
			foundTarget = true
		}
	}
	if !foundTarget {
		t.Fatalf("existing flower %d disappeared after reconcile", target.UserFlowerID)
	}
	if snap2.Revision <= revisionBefore {
		t.Fatalf("revision must increment on reconcile: before=%d after=%d", revisionBefore, snap2.Revision)
	}
	var initialized string
	if err := app2.WorldDB.QueryRow(`SELECT value FROM world_meta WHERE key = 'initialized'`).Scan(&initialized); err != nil || initialized != "1" {
		t.Fatalf("initialized meta = %q err=%v", initialized, err)
	}
	var placements int
	_ = app2.WorldDB.QueryRow(`SELECT COUNT(*) FROM world_flowers`).Scan(&placements)
	if placements != 6 {
		t.Fatalf("placements after reconcile = %d, want 6", placements)
	}
}

func TestStartupCrashBetweenCommitsReconcilesInitialLayout(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	_, _, snap := connectWS(t, srv.URL, token, "")
	revisionBefore := snap.Revision
	// Garden committed with 6 flowers, world transaction never committed.
	if _, err := app.WorldDB.Exec(`DELETE FROM world_flowers`); err != nil {
		t.Fatalf("clear placements: %v", err)
	}
	if _, err := app.WorldDB.Exec(`UPDATE world_meta SET value = '0' WHERE key = 'initialized'`); err != nil {
		t.Fatalf("set uninitialized: %v", err)
	}
	stopApp(srv, app)

	srv2, app2 := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv2, app2)
	token2 := loginUser(t, srv2.URL, "test-user", "test-user")
	_, _, snap2 := connectWS(t, srv2.URL, token2, "")
	if len(snap2.Flowers) != 6 {
		t.Fatalf("after crash reconcile flowers = %d, want 6", len(snap2.Flowers))
	}
	for pos, wantState := range map[[2]float64]string{
		{-3, -2}: "unwatered", {0, -2}: "watered", {3, -2}: "unwatered",
		{-3, 2}: "unwatered", {0, 2}: "dead", {3, 2}: "unwatered",
	} {
		f := findFlowerByPos(t, snap2, pos[0], pos[1])
		if f.State != wantState {
			t.Fatalf("reconciled flower at %v state=%q want %q", pos, f.State, wantState)
		}
	}
	if snap2.Revision <= revisionBefore {
		t.Fatalf("revision must increase after reconcile: %d <= %d", snap2.Revision, revisionBefore)
	}
}

func TestStartupRemovesOrphansAndAddsMissingPlacements(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	_, _, snap := connectWS(t, srv.URL, token, "")
	removedFlower := findFlowerByPos(t, snap, -3, -2) // unwatered: no dependent rows
	missingPlacement := findFlowerByPos(t, snap, -3, 2)
	if _, err := app.DB.Exec(`DELETE FROM user_flowers WHERE id = ?`, removedFlower.UserFlowerID); err != nil {
		t.Fatalf("delete garden flower: %v", err)
	}
	if _, err := app.WorldDB.Exec(`DELETE FROM world_flowers WHERE user_flower_id = ?`, missingPlacement.UserFlowerID); err != nil {
		t.Fatalf("delete placement: %v", err)
	}
	if _, err := app.WorldDB.Exec(`INSERT INTO world_flowers (user_flower_id, position_x, position_z, created_at) VALUES (99999, 0, 0, '2026-12-26T00:00:00Z')`); err != nil {
		t.Fatalf("insert orphan: %v", err)
	}
	stopApp(srv, app)

	srv2, app2 := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv2, app2)
	token2 := loginUser(t, srv2.URL, "test-user", "test-user")
	_, _, snap2 := connectWS(t, srv2.URL, token2, "")
	if len(snap2.Flowers) != 5 {
		t.Fatalf("snapshot flowers = %d, want 5", len(snap2.Flowers))
	}
	for _, f := range snap2.Flowers {
		if f.UserFlowerID == removedFlower.UserFlowerID {
			t.Fatalf("removed flower leaked: %+v", f)
		}
	}
	var orphanCount int
	if err := app2.WorldDB.QueryRow(`SELECT COUNT(*) FROM world_flowers WHERE user_flower_id = 99999`).Scan(&orphanCount); err != nil || orphanCount != 0 {
		t.Fatalf("orphan survived: %d err=%v", orphanCount, err)
	}
	gardenIDs := queryIntSet(t, app2.DB, `SELECT id FROM user_flowers WHERE user_id = 1`)
	placementIDs := queryIntSet(t, app2.WorldDB, `SELECT user_flower_id FROM world_flowers`)
	if len(gardenIDs) != 5 || len(placementIDs) != 5 {
		t.Fatalf("garden/placements sizes = %d/%d, want 5/5", len(gardenIDs), len(placementIDs))
	}
	for id := range gardenIDs {
		if !placementIDs[id] {
			t.Fatalf("flower %d has no placement", id)
		}
	}
}

func TestWorldResetRaceWithWaterAndTick(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	aliceToken := registerAndLogin(t, srv.URL, "alice")
	testUserToken := loginUser(t, srv.URL, "test-user", "test-user")
	var testUserID int
	if err := app.DB.QueryRow(`SELECT id FROM users WHERE username = 'test-user'`).Scan(&testUserID); err != nil {
		t.Fatalf("lookup test-user id: %v", err)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	type flowerItem struct {
		ID      int  `json:"id"`
		IsDried bool `json:"is_dried"`
	}
	allowedWater := map[int]bool{
		http.StatusOK:                  true,
		http.StatusNotFound:            true,
		http.StatusConflict:            true,
		http.StatusUnprocessableEntity: true,
	}

	for i := 0; i < 10; i++ {
		resp, data := doJSON(t, http.MethodGet, srv.URL+"/api/flowers/user/"+itoa(testUserID), aliceToken, nil)
		requireStatus(t, resp, http.StatusOK, data)
		var flowers []flowerItem
		if err := json.Unmarshal(data, &flowers); err != nil || len(flowers) == 0 {
			t.Fatalf("list flowers: err=%v len=%d %s", err, len(flowers), data)
		}
		targetID := flowers[0].ID
		for _, f := range flowers {
			if !f.IsDried {
				targetID = f.ID
				break
			}
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		var waterStatus, resetStatus, tickStatus int
		var resetBody []byte
		var waterErr, resetErr, tickErr error
		wg.Add(3)
		go func() {
			defer wg.Done()
			<-start
			waterStatus, _, waterErr = concurrentJSON(client, http.MethodPost, srv.URL+"/api/flowers/"+itoa(targetID)+"/water", aliceToken, nil)
		}()
		go func() {
			defer wg.Done()
			<-start
			resetStatus, resetBody, resetErr = concurrentJSON(client, http.MethodPost, srv.URL+"/api/world/reset", "", nil)
		}()
		go func() {
			defer wg.Done()
			<-start
			tickStatus, _, tickErr = concurrentJSON(client, http.MethodPost, srv.URL+"/api/dev/tick", aliceToken, nil)
		}()
		close(start)
		wg.Wait()

		if waterErr != nil || resetErr != nil || tickErr != nil {
			t.Fatalf("iteration %d errors: water=%v reset=%v tick=%v", i, waterErr, resetErr, tickErr)
		}
		if !allowedWater[waterStatus] {
			t.Fatalf("iteration %d water status = %d, want one of 200/404/409/422", i, waterStatus)
		}
		if resetStatus != http.StatusOK {
			t.Fatalf("iteration %d reset status = %d body=%s", i, resetStatus, resetBody)
		}
		if tickStatus != http.StatusOK {
			t.Fatalf("iteration %d tick status = %d", i, tickStatus)
		}
		var resetResp struct {
			Status   string `json:"status"`
			Revision int64  `json:"revision"`
		}
		if err := json.Unmarshal(resetBody, &resetResp); err != nil || resetResp.Status != "ok" || resetResp.Revision <= 0 {
			t.Fatalf("iteration %d reset body=%s err=%v", i, resetBody, err)
		}
	}

	// Final consistency: every test-user flower has an exact placement and no orphans remain.
	gardenIDs := queryIntSet(t, app.DB, `SELECT id FROM user_flowers WHERE user_id = (SELECT id FROM users WHERE username = 'test-user')`)
	placementIDs := queryIntSet(t, app.WorldDB, `SELECT user_flower_id FROM world_flowers`)
	if len(gardenIDs) != len(placementIDs) {
		t.Fatalf("inconsistent world after race: flowers=%d placements=%d", len(gardenIDs), len(placementIDs))
	}
	for id := range gardenIDs {
		if !placementIDs[id] {
			t.Fatalf("flower %d has no placement after race", id)
		}
	}
	for id := range placementIDs {
		if !gardenIDs[id] {
			t.Fatalf("orphan placement %d after race", id)
		}
	}
	_, raw, snap := connectWS(t, srv.URL, testUserToken, "")
	schemas := compileContractSchemas(t)
	validateAgainstContract(t, schemas, "SnapshotPayload", raw)
	if len(snap.Flowers) != 6 {
		t.Fatalf("final snapshot flowers = %d, want 6", len(snap.Flowers))
	}
}

func TestWorldResetOpenInProduction(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvProduction, dir)
	defer stopApp(srv, app)
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/world/reset", "", nil)
	requireStatus(t, resp, http.StatusOK, data)
	var body struct {
		Status   string `json:"status"`
		Revision int64  `json:"revision"`
	}
	if err := json.Unmarshal(data, &body); err != nil || body.Status != "ok" || body.Revision <= 0 {
		t.Fatalf("reset response: %s", data)
	}
}

func concurrentJSON(client *http.Client, method, url, token string, body any) (int, []byte, error) {
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, url, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.Bytes(), nil
}

func stringsContains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}

func queryIntSet(t *testing.T, db interface {
	Query(string, ...any) (*sql.Rows, error)
}, query string) map[int]bool {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()
	set := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan: %v", err)
		}
		set[id] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows err: %v", err)
	}
	return set
}
