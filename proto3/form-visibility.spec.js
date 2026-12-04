"use strict";

const assert = require("node:assert/strict");
const { test } = require("node:test");
const { plugin } = require("./sillygirl");

test("old visibility method is not exposed", () => {
    assert.equal(plugin.Form.string().visibleWhen, undefined);
});

test("visible compiles a JS condition to serializable data", () => {
    const field = plugin.Form.string().visible(values =>
        values.mode === "manual" || !values.disabled && values["retry-count"] >= -1
    );
    assert.deepEqual(JSON.parse(JSON.stringify(field))["ui:visible"], ["||",
        ["===", ["field", "mode"], ["literal", "manual"]],
        ["&&", ["!", ["field", "disabled"]], [">=", ["field", "retry-count"], ["literal", -1]]],
    ]);
    assert.deepEqual(plugin.Form.string().visible((form) => form.mode === '\u624B\'').toJSON()["ui:visible"],
        ["===", ["field", "mode"], ["literal", "手'"]]);
    assert.deepEqual(plugin.Form.string().visible(form => !(form.primary || form.secondary)).toJSON()["ui:visible"],
        ["!", ["||", ["field", "primary"], ["field", "secondary"]]]);
});

test("visible rejects non-expression callbacks and syntax outside the supported subset", () => {
    const mode = "manual";
    for (const condition of [
        "form.enabled", form => form.enabled(), form => form.mode === mode,
        form => form.flags.enabled, form => { return form.enabled; },
        form => form.mode == "manual", async form => form.enabled,
    ]) {
        assert.throws(() => plugin.Form.string().visible(condition), /visible\(\)/);
    }
});
