import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { reactive, effect } from "vue";
import { pluginConfigFieldVisible } from "../src/composables/admin/formVisibility.ts";

test("the rule emitted by both preloads drives admin field visibility", () => {
  const rule = JSON.parse(readFileSync(new URL("../../proto3/fixtures/conditional-form-rule.json", import.meta.url), "utf8"));
  const field = { key: "token", prop: { "ui:visible": rule } };
  const form = reactive({ mode: "auto", token: "existing" });
  const shown = [];
  effect(() => shown.push(pluginConfigFieldVisible(field, { form })));
  form.mode = "manual";
  form.mode = "auto";
  assert.deepEqual(shown, [false, true, false]);
  assert.equal(form.token, "existing");
});

test("new rules follow form edits and use JS strict equality", () => {
  const form = reactive({ mode: "mixed", override: "true", openid: "saved" });
  const field = { key: "openid", prop: { "ui:visible": ["||",
    ["===", ["field", "mode"], ["literal", "manual"]],
    ["&&", ["===", ["field", "override"], ["literal", true]], ["!", ["field", "disabled"]]],
  ] } };
  const seen = [];
  effect(() => seen.push(pluginConfigFieldVisible(field, { form })));
  form.override = true;
  form.disabled = true;
  form.mode = "manual";
  assert.deepEqual(seen, [false, true, false, true]);
  assert.equal(form.openid, "saved");
});

test("without an explicit current rule fields stay visible", () => {
  const field = { key: "openid", prop: { "ui:visibleWhen": { field: "enabled", value: false } } };
  const context = { form: { enabled: "true", account_mode: "mixed" }, schemaProperties: { account_mode: {} } };
  assert.equal(pluginConfigFieldVisible(field, context), true);
  assert.equal(pluginConfigFieldVisible({ ...field, prop: {} }, context), true);
  assert.equal(pluginConfigFieldVisible({ ...field, prop: { ...field.prop, "ui:visible": ["literal", false] } }, context), false);
  assert.equal(pluginConfigFieldVisible({ key: "host", prop: {} }, context), true);
});

test("conditions short-circuit and malformed rules do not hide the field", () => {
  const visible = (rule, form = {}) => pluginConfigFieldVisible({ key: "token", prop: { "ui:visible": rule } }, { form });
  const form = { get disabled() { assert.fail("right-hand operand was read"); } };
  assert.equal(visible(["&&", ["literal", false], ["field", "disabled"]], form), false);
  assert.equal(visible([">=", ["field", "count"], ["literal", 2]], { count: 2 }), true);
  assert.equal(visible(["field", "enabled"], Object.create({ enabled: true })), false);
  assert.equal(visible(["unknown"]), true);
  assert.equal(visible("form => false"), true);
});
