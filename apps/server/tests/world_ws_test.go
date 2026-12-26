package tests_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/iwwwanow/garden/apps/server/config"
)

func TestWorldInitialStateAndRestart(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvProduction, dir)
	schemas := compileContractSchemas(t)

	// test-user is created on startup and can log in with the temporary credentials.
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]any{
		"username": "test-user", "password": "test-user",
	})
	requireStatus(t, resp, http.StatusOK, data)
	var login struct {
		Token string `json:"token"`
		User  struct {
			ID        int    `json:"id"`
			Username  string `json:"username"`
			FirstName string `json:"first_name"`
		} `json:"user"`
	}
	if err := json.Unmarshal(data, &login); err != nil {
		t.Fatalf("login json: %v", err)
	}
	if login.User.ID != 1 || login.User.Username != "test-user" || login.User.FirstName != "Test User" {
		t.Fatalf("unexpected test-user: %+v", login.User)
	}
	token := login.Token

	conn, raw, snap := connectWS(t, srv.URL, token, "")
	validateAgainstContract(t, schemas, "SnapshotPayload", raw)
	if snap.Owner != "test-user" || len(snap.Flowers) != 6 || snap.Revision <= 0 {
		t.Fatalf("unexpected initial snapshot: %+v", snap)
	}
	wantTemplates := map[[2]float64]int{
		{-3, -2}: 1, {0, -2}: 2, {3, -2}: 3,
		{-3, 2}: 1, {0, 2}: 2, {3, 2}: 3,
	}
	wantStates := map[[2]float64]string{
		{-3, -2}: "unwatered", {0, -2}: "watered", {3, -2}: "unwatered",
		{-3, 2}: "unwatered", {0, 2}: "dead", {3, 2}: "unwatered",
	}
	for pos, wantFlowerID := range wantTemplates {
		f := findFlowerByPos(t, snap, pos[0], pos[1])
		if f.FlowerID != wantFlowerID {
			t.Fatalf("flower at %v template = %d, want %d", pos, f.FlowerID, wantFlowerID)
		}
		if f.State != wantStates[pos] {
			t.Fatalf("flower at %v state = %q, want %q", pos, f.State, wantStates[pos])
		}
		if f.Day != 1 || f.TotalFD != 1 {
			t.Fatalf("flower at %v day/total_fd = %d/%d", pos, f.Day, f.TotalFD)
		}
		if f.ImagePath == "" {
			t.Fatalf("flower at %v has empty image_path", pos)
		}
	}
	watered := findFlowerByPos(t, snap, 0, -2)
	if watered.LastWateredAt == nil || watered.IsDried {
		t.Fatalf("watered flower missing last_watered_at: %+v", watered)
	}
	dead := findFlowerByPos(t, snap, 0, 2)
	if !dead.IsDried || dead.DriedAt == nil {
		t.Fatalf("dead flower missing dried_at: %+v", dead)
	}

	// Water an unwatered flower, then restart: state must persist with the same 6 flowers.
	target := findFlowerByPos(t, snap, -3, -2)
	waterResp, waterBody := doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(target.UserFlowerID)+"/water", token, nil)
	requireStatus(t, waterResp, http.StatusOK, waterBody)
	// Drain the broadcast snapshot so the connection is quiet.
	_, wateredSnap := readWSSnapshot(t, conn)
	if findFlowerByPos(t, wateredSnap, -3, -2).State != "watered" {
		t.Fatalf("REST watering not reflected in snapshot: %+v", wateredSnap)
	}
	revisionBeforeRestart := wateredSnap.Revision
	_ = conn.Close(websocket.StatusNormalClosure, "restart")

	stopApp(srv, app)

	srv2, app2 := mustCompose(t, config.EnvProduction, dir)
	defer stopApp(srv2, app2)
	conn2, raw2, snap2 := connectWS(t, srv2.URL, token, "")
	validateAgainstContract(t, schemas, "SnapshotPayload", raw2)
	_ = conn2
	if len(snap2.Flowers) != 6 {
		t.Fatalf("after restart flowers = %d, want 6", len(snap2.Flowers))
	}
	if findFlowerByPos(t, snap2, -3, -2).State != "watered" {
		t.Fatalf("watered state lost after restart: %+v", snap2)
	}
	if snap2.Revision < revisionBeforeRestart {
		t.Fatalf("revision went backwards: %d < %d", snap2.Revision, revisionBeforeRestart)
	}
}

func TestWorldWSAuthOriginAndLimits(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvProduction, dir)
	defer stopApp(srv, app)
	schemas := compileContractSchemas(t)
	token := loginUser(t, srv.URL, "test-user", "test-user")

	// Allowed battle origins and absent Origin (native clients).
	for _, origin := range []string{"", "https://circle.garden.iwwwanow.ru", "https://sphere.garden.iwwwanow.ru", "https://circle.garden.iwwwanow.ru:443"} {
		conn, raw, snap := connectWS(t, srv.URL, token, origin)
		validateAgainstContract(t, schemas, "SnapshotPayload", raw)
		if len(snap.Flowers) != 6 {
			t.Fatalf("origin %q: flowers = %d", origin, len(snap.Flowers))
		}
		_ = conn.Close(websocket.StatusNormalClosure, "done")
	}

	// Foreign browser origin is rejected before upgrade.
	conn, resp, err := dialWS(srv.URL, "https://evil.example")
	if err == nil {
		_ = conn.CloseNow()
		t.Fatal("foreign origin must be rejected")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("foreign origin status = %d, want 403", status)
	}

	// Missing/invalid token: error then close.
	for name, authMessage := range map[string]any{
		"invalid token": map[string]any{"type": "auth", "token": "invalid-token"},
		"empty token":   map[string]any{"type": "auth", "token": ""},
		"wrong type":    map[string]any{"type": "water", "user_flower_id": 1},
	} {
		t.Run(name, func(t *testing.T) {
			c, resp, err := dialWS(srv.URL, "")
			if err != nil {
				status := 0
				if resp != nil {
					status = resp.StatusCode
				}
				t.Fatalf("dial: %v status=%d", err, status)
			}
			defer c.CloseNow()
			writeWSJSON(t, c, authMessage)
			raw, msg := readWSError(t, c)
			validateAgainstContract(t, schemas, "ErrorPayload", raw)
			if msg.Code != "unauthorized" {
				t.Fatalf("error code = %q, want unauthorized", msg.Code)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if _, _, err := c.Read(ctx); err == nil {
				t.Fatal("connection should close after unauthorized")
			}
		})
	}

	// Malformed first message.
	c, _, err := dialWS(srv.URL, "")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	writeWSRaw(t, c, []byte("{not-json"))
	raw, msg := readWSError(t, c)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "invalid_message" {
		t.Fatalf("malformed auth code = %q, want invalid_message", msg.Code)
	}
	_ = c.CloseNow()

	// Auth timeout (5s).
	start := time.Now()
	c, _, err = dialWS(srv.URL, "")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	raw, msg = readWSError(t, c)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "auth_timeout" {
		t.Fatalf("timeout code = %q, want auth_timeout", msg.Code)
	}
	if elapsed := time.Since(start); elapsed < 4*time.Second || elapsed > 8*time.Second {
		t.Fatalf("auth timeout elapsed = %v, want about 5s", elapsed)
	}
	_ = c.CloseNow()
}

func TestWorldWSValidOriginInDevelopment(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	token := loginUser(t, srv.URL, "test-user", "test-user")

	for _, origin := range []string{"http://localhost:5173", "http://127.0.0.1:8080", "https://localhost:3000"} {
		conn, _, _ := connectWS(t, srv.URL, token, origin)
		_ = conn.Close(websocket.StatusNormalClosure, "done")
	}
	conn, resp, err := dialWS(srv.URL, "https://evil.example")
	if err == nil {
		_ = conn.CloseNow()
		t.Fatal("foreign origin must be rejected in development")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign origin status = %v, want 403", resp)
	}
}

func TestWorldWSDeletedUserTokenRejected(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)

	// Register a user, keep the valid token, then wipe users via the unchanged dev reset.
	aliceToken := registerAndLogin(t, srv.URL, "alice")
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/dev/reset", aliceToken, nil)
	requireStatus(t, resp, http.StatusOK, data)
	if !strings.Contains(string(data), `"note":"all user data cleared"`) {
		t.Fatalf("unexpected dev reset response: %s", data)
	}

	conn, restResp, err := dialWS(srv.URL, "")
	if err != nil {
		status := 0
		if restResp != nil {
			status = restResp.StatusCode
		}
		t.Fatalf("dial: %v status=%d", err, status)
	}
	defer conn.CloseNow()
	writeWSJSON(t, conn, map[string]any{"type": "auth", "token": aliceToken})
	_, msg := readWSError(t, conn)
	if msg.Code != "unauthorized" {
		t.Fatalf("deleted user token code = %q, want unauthorized", msg.Code)
	}
}

func TestWorldWSWateringBroadcastAndErrors(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	schemas := compileContractSchemas(t)

	aliceToken := registerAndLogin(t, srv.URL, "alice")
	bobToken := registerAndLogin(t, srv.URL, "bob")

	aliceConn, aliceRaw, aliceSnap := connectWS(t, srv.URL, aliceToken, "http://localhost:5173")
	validateAgainstContract(t, schemas, "SnapshotPayload", aliceRaw)
	bobConn, bobRaw, bobSnap := connectWS(t, srv.URL, bobToken, "")
	validateAgainstContract(t, schemas, "SnapshotPayload", bobRaw)
	if aliceSnap.Revision != bobSnap.Revision {
		t.Fatalf("initial revisions differ: %d vs %d", aliceSnap.Revision, bobSnap.Revision)
	}
	revision := bobSnap.Revision

	target := findFlowerByPos(t, bobSnap, -3, -2)
	// Validate the client auth/water messages against their contract schemas too.
	authRaw := writeWSJSON(t, aliceConn, map[string]any{"type": "auth", "token": aliceToken}) // resent after auth is invalid_message
	validateAgainstContract(t, schemas, "AuthPayload", authRaw)
	_ = authRaw
	// The server answers the unexpected auth command with an error only to alice.
	errRaw, errMsg := readWSError(t, aliceConn)
	validateAgainstContract(t, schemas, "ErrorPayload", errRaw)
	if errMsg.Code != "invalid_message" {
		t.Fatalf("re-sent auth code = %q, want invalid_message", errMsg.Code)
	}

	waterCmd := map[string]any{"type": "water", "user_flower_id": target.UserFlowerID}
	waterRaw := writeWSJSON(t, aliceConn, waterCmd)
	validateAgainstContract(t, schemas, "WaterPayload", waterRaw)

	aliceSnapRaw, aliceSnapAfter := readWSSnapshot(t, aliceConn)
	validateAgainstContract(t, schemas, "SnapshotPayload", aliceSnapRaw)
	bobSnapRaw, bobSnapAfter := readWSSnapshot(t, bobConn)
	validateAgainstContract(t, schemas, "SnapshotPayload", bobSnapRaw)

	if aliceSnapAfter.Revision <= revision || bobSnapAfter.Revision != aliceSnapAfter.Revision {
		t.Fatalf("unexpected revisions after water: before=%d alice=%d bob=%d", revision, aliceSnapAfter.Revision, bobSnapAfter.Revision)
	}
	if got := findFlowerByPos(t, bobSnapAfter, -3, -2).State; got != "watered" {
		t.Fatalf("bob did not see alice's watering: state=%q", got)
	}
	revision = bobSnapAfter.Revision

	// Second watering returns already_watered only to the requester and does not bump revision.
	writeWSJSON(t, bobConn, waterCmd)
	dupRaw, dupMsg := readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", dupRaw)
	if dupMsg.Code != "already_watered" {
		t.Fatalf("duplicate water code = %q", dupMsg.Code)
	}

	// Other command validation errors.
	writeWSJSON(t, bobConn, map[string]any{"type": "water", "user_flower_id": 0})
	raw, msg := readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "invalid_flower_id" {
		t.Fatalf("invalid id code = %q", msg.Code)
	}
	writeWSJSON(t, bobConn, map[string]any{"type": "water", "user_flower_id": 999999})
	raw, msg = readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "not_found" {
		t.Fatalf("missing flower code = %q", msg.Code)
	}
	dead := findFlowerByPos(t, bobSnap, 0, 2)
	writeWSJSON(t, bobConn, map[string]any{"type": "water", "user_flower_id": dead.UserFlowerID})
	raw, msg = readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "flower_dried" {
		t.Fatalf("dead flower code = %q", msg.Code)
	}
	writeWSRaw(t, bobConn, []byte("{bad"))
	raw, msg = readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "invalid_message" {
		t.Fatalf("invalid json code = %q", msg.Code)
	}
	writeWSJSON(t, bobConn, map[string]any{"type": "unknown"})
	raw, msg = readWSError(t, bobConn)
	validateAgainstContract(t, schemas, "ErrorPayload", raw)
	if msg.Code != "invalid_message" {
		t.Fatalf("unknown type code = %q", msg.Code)
	}

	// REST watering by bob broadcasts to both clients and increments revision once.
	second := findFlowerByPos(t, bobSnap, 3, -2)
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(second.UserFlowerID)+"/water", bobToken, nil)
	requireStatus(t, resp, http.StatusOK, data)

	_, aliceSnapAfter = readWSSnapshot(t, aliceConn)
	_, bobSnapAfter = readWSSnapshot(t, bobConn)
	if aliceSnapAfter.Revision != revision+1 || bobSnapAfter.Revision != revision+1 {
		t.Fatalf("REST water revision: before=%d alice=%d bob=%d", revision, aliceSnapAfter.Revision, bobSnapAfter.Revision)
	}
	if findFlowerByPos(t, aliceSnapAfter, 3, -2).State != "watered" {
		t.Fatalf("REST watering not broadcast: %+v", aliceSnapAfter)
	}
	revision = aliceSnapAfter.Revision

	// REST plant (alice plants her starter seed) also broadcasts a fresh snapshot.
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", aliceToken, map[string]any{"flower_id": 1})
	requireStatus(t, resp, http.StatusCreated, data)
	_, aliceSnapAfter = readWSSnapshot(t, aliceConn)
	_, bobSnapAfter = readWSSnapshot(t, bobConn)
	if aliceSnapAfter.Revision != revision+1 || bobSnapAfter.Revision != revision+1 {
		t.Fatalf("plant revision: before=%d alice=%d bob=%d", revision, aliceSnapAfter.Revision, bobSnapAfter.Revision)
	}
	revision = bobSnapAfter.Revision

	// Dev tick changes the shared garden and broadcasts.
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/tick", bobToken, nil)
	requireStatus(t, resp, http.StatusOK, data)
	_, aliceSnapAfter = readWSSnapshot(t, aliceConn)
	_, bobSnapAfter = readWSSnapshot(t, bobConn)
	if aliceSnapAfter.Revision <= revision || bobSnapAfter.Revision != aliceSnapAfter.Revision {
		t.Fatalf("tick revision: before=%d alice=%d bob=%d", revision, aliceSnapAfter.Revision, bobSnapAfter.Revision)
	}
	// Unwatered active flowers dry after the tick.
	if got := findFlowerByPos(t, bobSnapAfter, -3, 2).State; got != "dead" {
		t.Fatalf("flower at (-3,2) after tick = %q, want dead", got)
	}
}

func TestWorldResetBroadcastsAndPreservesData(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	schemas := compileContractSchemas(t)

	aliceToken := registerAndLogin(t, srv.URL, "alice")
	bobToken := registerAndLogin(t, srv.URL, "bob")
	testUserToken := loginUser(t, srv.URL, "test-user", "test-user")

	aliceConn, aliceRaw, initial := connectWS(t, srv.URL, aliceToken, "")
	validateAgainstContract(t, schemas, "SnapshotPayload", aliceRaw)
	bobConn, _, _ := connectWS(t, srv.URL, bobToken, "")
	_ = bobConn

	// Other user data that must survive reset.
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", bobToken, map[string]any{"flower_id": 1})
	requireStatus(t, resp, http.StatusCreated, data)
	var bobFlower struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(data, &bobFlower)

	// tick_runs row that must survive reset.
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/tick", bobToken, nil)
	requireStatus(t, resp, http.StatusOK, data)
	var afterTick snapshotMessage
	for {
		_, snap := readWSSnapshot(t, aliceConn)
		if findFlowerByPos(t, snap, -3, -2).State == "dead" {
			afterTick = snap
			break
		}
	}
	_ = initial

	// Mutate the shared garden after the tick: water a still-active flower,
	// add seeds/notifications/request for test-user.
	var target snapshotFlower
	foundActive := false
	for _, f := range afterTick.Flowers {
		if !f.IsDried {
			target = f
			foundActive = true
			break
		}
	}
	if !foundActive {
		t.Fatalf("no active flower after tick: %+v", afterTick.Flowers)
	}
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(target.UserFlowerID)+"/water", aliceToken, nil)
	requireStatus(t, resp, http.StatusOK, data)
	_, _ = readWSSnapshot(t, aliceConn)

	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/seeds", testUserToken, map[string]any{"flower_id": 1, "quantity": 2})
	requireStatus(t, resp, http.StatusOK, data)
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+itoa(target.UserFlowerID)+"/request-watering", bobToken, nil)
	requireStatus(t, resp, http.StatusOK, data)

	// Snapshot the preserved state before reset.
	var tickCountBefore int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM tick_runs`).Scan(&tickCountBefore); err != nil || tickCountBefore == 0 {
		t.Fatalf("tick_runs before reset: count=%d err=%v", tickCountBefore, err)
	}

	// Open reset route without auth.
	resetResp, resetData := doJSON(t, http.MethodPost, srv.URL+"/api/world/reset", "", nil)
	requireStatus(t, resetResp, http.StatusOK, resetData)
	var resetBody struct {
		Status   string `json:"status"`
		Revision int64  `json:"revision"`
	}
	if err := json.Unmarshal(resetData, &resetBody); err != nil || resetBody.Status != "ok" || resetBody.Revision <= initial.Revision {
		t.Fatalf("unexpected reset response: %s", resetData)
	}

	// Connected client receives the reset snapshot.
	var resetSnap snapshotMessage
	var resetRaw []byte
	for {
		raw, snap := readWSSnapshot(t, aliceConn)
		validateAgainstContract(t, schemas, "SnapshotPayload", raw)
		if snap.Revision == resetBody.Revision {
			resetRaw, resetSnap = raw, snap
			break
		}
	}
	_ = resetRaw
	if resetSnap.Owner != "test-user" || len(resetSnap.Flowers) != 6 {
		t.Fatalf("reset snapshot: %+v", resetSnap)
	}
	for pos, wantState := range map[[2]float64]string{
		{-3, -2}: "unwatered", {0, -2}: "watered", {3, -2}: "unwatered",
		{-3, 2}: "unwatered", {0, 2}: "dead", {3, 2}: "unwatered",
	} {
		f := findFlowerByPos(t, resetSnap, pos[0], pos[1])
		if f.State != wantState {
			t.Fatalf("reset flower at %v state = %q, want %q", pos, f.State, wantState)
		}
	}

	// Account, other users' data, tick_runs and bob flower are preserved.
	var testUserCount, tickCountAfter, bobFlowerCount, ownerSeedCount, ownerNotifCount int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'test-user'`).Scan(&testUserCount); err != nil || testUserCount != 1 {
		t.Fatalf("test-user account after reset: count=%d err=%v", testUserCount, err)
	}
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM tick_runs`).Scan(&tickCountAfter); err != nil || tickCountAfter != tickCountBefore {
		t.Fatalf("tick_runs after reset: before=%d after=%d err=%v", tickCountBefore, tickCountAfter, err)
	}
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM user_flowers WHERE id = ?`, bobFlower.ID).Scan(&bobFlowerCount); err != nil || bobFlowerCount != 1 {
		t.Fatalf("bob flower after reset: count=%d err=%v", bobFlowerCount, err)
	}
	ownerID := resetSnap.Flowers[0].UserFlowerID
	var ownerUserID int
	if err := app.DB.QueryRow(`SELECT user_id FROM user_flowers WHERE id = ?`, ownerID).Scan(&ownerUserID); err != nil {
		t.Fatalf("owner id: %v", err)
	}
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM seeds WHERE user_id = ?`, ownerUserID).Scan(&ownerSeedCount); err != nil || ownerSeedCount != 0 {
		t.Fatalf("test-user seeds after reset: %d err=%v", ownerSeedCount, err)
	}
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ?`, ownerUserID).Scan(&ownerNotifCount); err != nil || ownerNotifCount != 0 {
		t.Fatalf("test-user notifications after reset: %d err=%v", ownerNotifCount, err)
	}
	var requestCount int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM watering_requests`).Scan(&requestCount); err != nil || requestCount != 0 {
		t.Fatalf("watering_requests after reset: %d err=%v", requestCount, err)
	}
	// test-user login still works with the same password.
	testUserToken = loginUser(t, srv.URL, "test-user", "test-user")

	// Second reset is semantically idempotent: same normalized state, higher revision.
	secondResp, secondData := doJSON(t, http.MethodPost, srv.URL+"/api/world/reset", "", nil)
	requireStatus(t, secondResp, http.StatusOK, secondData)
	var secondBody struct {
		Status   string `json:"status"`
		Revision int64  `json:"revision"`
	}
	_ = json.Unmarshal(secondData, &secondBody)
	if secondBody.Revision <= resetBody.Revision {
		t.Fatalf("second reset revision = %d, want > %d", secondBody.Revision, resetBody.Revision)
	}
	var secondSnap snapshotMessage
	for {
		raw, snap := readWSSnapshot(t, aliceConn)
		validateAgainstContract(t, schemas, "SnapshotPayload", raw)
		if snap.Revision == secondBody.Revision {
			secondSnap = snap
			break
		}
	}
	if normalizedSnapshot(secondSnap) != normalizedSnapshot(resetSnap) {
		t.Fatalf("second reset differs:\nfirst:  %s\nsecond: %s", normalizedSnapshot(resetSnap), normalizedSnapshot(secondSnap))
	}
}

func TestWorldVisibilityBroadcastFiltersHiddenFlower(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)

	testUserToken := loginUser(t, srv.URL, "test-user", "test-user")
	bobToken := registerAndLogin(t, srv.URL, "bob")

	ownerConn, _, _ := connectWS(t, srv.URL, testUserToken, "")
	bobConn, _, bobSnap := connectWS(t, srv.URL, bobToken, "")
	_ = ownerConn
	dead := findFlowerByPos(t, bobSnap, 0, 2)

	resp, data := doJSON(t, http.MethodPatch, srv.URL+"/api/herbarium/"+itoa(dead.UserFlowerID)+"/visibility", testUserToken, map[string]any{"hidden": true})
	requireStatus(t, resp, http.StatusOK, data)

	_, ownerAfter := readWSSnapshot(t, ownerConn)
	_, bobAfter := readWSSnapshot(t, bobConn)
	if len(ownerAfter.Flowers) != 6 {
		t.Fatalf("owner must still see hidden flower, got %d", len(ownerAfter.Flowers))
	}
	if len(bobAfter.Flowers) != 5 {
		t.Fatalf("non-owner snapshot must hide dried hidden flower, got %d", len(bobAfter.Flowers))
	}
	for _, f := range bobAfter.Flowers {
		if f.UserFlowerID == dead.UserFlowerID {
			t.Fatalf("hidden flower leaked to non-owner: %+v", f)
		}
	}
}

func TestWorldWSConnectionLimit(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	token := loginUser(t, srv.URL, "test-user", "test-user")

	conns := make([]*websocket.Conn, 0, 64)
	defer func() {
		for _, c := range conns {
			_ = c.CloseNow()
		}
	}()
	for i := 0; i < 64; i++ {
		conn, _, _ := connectWS(t, srv.URL, token, "")
		conns = append(conns, conn)
	}
	// 65th connection is rejected before upgrade with HTTP 503.
	extra, resp, err := dialWS(srv.URL, "")
	if err == nil {
		_ = extra.CloseNow()
		t.Fatal("65th connection must be rejected")
	}
	if resp == nil || resp.StatusCode != http.StatusServiceUnavailable {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("65th status = %d, want 503", status)
	}

	// Closing one connection releases the slot.
	if err := conns[0].Close(websocket.StatusNormalClosure, "free slot"); err != nil {
		t.Logf("close error: %v", err)
	}
	conns = conns[1:]
	deadline := time.Now().Add(3 * time.Second)
	for {
		conn, _, dialErr := dialWS(srv.URL, "")
		if dialErr == nil {
			_ = conn.CloseNow()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("slot was not released: %v", dialErr)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWorldWSReadLimit(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	defer stopApp(srv, app)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	conn, _, _ := connectWS(t, srv.URL, token, "")
	oversized := []byte(`{"type":"water","user_flower_id":1,"pad":"` + strings.Repeat("x", maxTestMessage+100) + `"}`)
	writeWSRaw(t, conn, oversized)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for {
		_, _, err := conn.Read(ctx)
		if err != nil {
			break
		}
	}
	if ctx.Err() != nil {
		t.Fatal("oversized message did not close the connection")
	}
}
