import { describe, expect, test } from "bun:test";
import {
  worldAuthMessageSchema,
  worldErrorMessageSchema,
  worldFlowerSchema,
  worldSnapshotMessageSchema,
  worldWaterMessageSchema,
} from "./world-ws-validation.helper";

type JsonSchemaNode = {
  required?: string[];
  properties?: Record<string, JsonSchemaNode>;
  enum?: string[];
  const?: string;
  items?: JsonSchemaNode;
};

type ContractDocument = {
  components: {
    schemas: Record<string, JsonSchemaNode>;
  };
};

const contractUrl = new URL("../../../../../docs/asyncapi.json", import.meta.url);
const expectedErrorCodes = [
  "already_watered",
  "auth_timeout",
  "flower_dried",
  "internal",
  "invalid_flower_id",
  "invalid_message",
  "not_found",
  "unauthorized",
];

function propertyKeys(schema: JsonSchemaNode): string[] {
  return Object.keys(schema.properties ?? {}).sort();
}

function contractSchema(document: ContractDocument, name: string): JsonSchemaNode {
  const schema = document.components.schemas[name];
  if (!schema) throw new Error(`Contract schema ${name} is missing`);
  return schema;
}

describe("world WS schemas match docs/asyncapi.json", () => {
  test("required/properties/const match contract payload schemas", async () => {
    const document = (await Bun.file(contractUrl).json()) as ContractDocument;
    const auth = contractSchema(document, "AuthPayload");
    const water = contractSchema(document, "WaterPayload");
    const snapshot = contractSchema(document, "SnapshotPayload");
    const error = contractSchema(document, "ErrorPayload");
    const flowerItem = snapshot.properties?.flowers?.items;
    if (!flowerItem) throw new Error("SnapshotPayload flower item schema is missing");

    expect(propertyKeys(auth)).toEqual(Object.keys(worldAuthMessageSchema.shape).sort());
    expect([...(auth.required ?? [])].sort()).toEqual(propertyKeys(auth));
    expect(auth.properties?.type?.const).toBe("auth");

    expect(propertyKeys(water)).toEqual(Object.keys(worldWaterMessageSchema.shape).sort());
    expect([...(water.required ?? [])].sort()).toEqual(propertyKeys(water));
    expect(water.properties?.type?.const).toBe("water");

    expect(propertyKeys(snapshot)).toEqual(Object.keys(worldSnapshotMessageSchema.shape).sort());
    expect([...(snapshot.required ?? [])].sort()).toEqual(propertyKeys(snapshot));
    expect(snapshot.properties?.type?.const).toBe("snapshot");

    expect(propertyKeys(error)).toEqual(Object.keys(worldErrorMessageSchema.shape).sort());
    expect([...(error.required ?? [])].sort()).toEqual(propertyKeys(error));
    expect(error.properties?.type?.const).toBe("error");

    expect(propertyKeys(flowerItem)).toEqual(Object.keys(worldFlowerSchema.shape).sort());
    expect([...(flowerItem.required ?? [])].sort()).toEqual(propertyKeys(flowerItem));
  });

  test("enums from contract are accepted and unknown values rejected", async () => {
    const document = (await Bun.file(contractUrl).json()) as ContractDocument;
    const snapshot = contractSchema(document, "SnapshotPayload");
    const stateValues = snapshot.properties?.flowers?.items?.properties?.state?.enum ?? [];
    const codeValues = contractSchema(document, "ErrorPayload").properties?.code?.enum ?? [];
    if (stateValues.length === 0 || codeValues.length === 0) {
      throw new Error("Contract enums are missing");
    }
    expect([...codeValues].sort()).toEqual(expectedErrorCodes);
    expect([...stateValues].sort()).toEqual(["dead", "unwatered", "watered"]);

    for (const code of codeValues) {
      expect(worldErrorMessageSchema.safeParse({ type: "error", code, message: "x" }).success).toBe(true);
    }
    expect(worldErrorMessageSchema.safeParse({ type: "error", code: "nope", message: "x" }).success).toBe(false);

    for (const state of stateValues) {
      const result = worldSnapshotMessageSchema.safeParse({
        type: "snapshot",
        revision: 0,
        owner: "test-user",
        flowers: [
          {
            user_flower_id: 1,
            flower_id: 1,
            image_path: "/flowers/1_rose.png",
            day: 1,
            state,
            is_dried: state === "dead",
            dried_at: state === "dead" ? "2026-12-26T00:00:00Z" : null,
            last_watered_at: state === "watered" ? "2026-12-26T00:00:00Z" : null,
            total_fd: 0,
            position_x: -3,
            position_z: -2,
          },
        ],
      });
      expect(result.success).toBe(true);
    }
  });

  test("validates client messages and snapshot payloads", () => {
    expect(worldAuthMessageSchema.safeParse({ type: "auth", token: "jwt" }).success).toBe(true);
    expect(worldAuthMessageSchema.safeParse({ type: "auth", token: 1 }).success).toBe(false);
    expect(worldWaterMessageSchema.safeParse({ type: "water", user_flower_id: 1 }).success).toBe(true);
    expect(worldWaterMessageSchema.safeParse({ type: "water", user_flower_id: 0 }).success).toBe(false);

    const snapshot = {
      type: "snapshot",
      revision: 2,
      owner: "test-user",
      flowers: [
        {
          user_flower_id: 1,
          flower_id: 1,
          image_path: "/flowers/1_rose.png",
          day: 1,
          state: "unwatered",
          is_dried: false,
          dried_at: null,
          last_watered_at: null,
          total_fd: 0,
          position_x: -3,
          position_z: -2,
        },
      ],
    };
    expect(worldSnapshotMessageSchema.safeParse(snapshot).success).toBe(true);
    const broken = { ...snapshot, flowers: [{ ...snapshot.flowers[0], state: "withered" }] };
    expect(worldSnapshotMessageSchema.safeParse(broken).success).toBe(false);
    expect(worldSnapshotMessageSchema.safeParse({ ...snapshot, revision: -1 }).success).toBe(false);
  });
});
