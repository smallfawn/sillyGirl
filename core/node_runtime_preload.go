package core

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/smallfawn/sillyGirl/utils"
)

var nodeRuntimePreloadCache sync.Map

func ensureNodeRuntimePreload() (string, error) {
	dir := filepath.Join(utils.ExecPath, "language", "node")
	path := filepath.Join(dir, "sillygirl-runtime-preload.js")
	if _, ok := nodeRuntimePreloadCache.Load(path); ok {
		return path, nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	if err := copyNodeFormRuntime(dir); err != nil {
		return "", err
	}
	if err := writeFileIfChanged(path, []byte(nodeRuntimePreloadScript), 0644); err != nil {
		return "", err
	}
	nodeRuntimePreloadCache.Store(path, true)
	return path, nil
}

func copyNodeFormRuntime(dir string) error {
	for _, name := range []string{"form-schema.js", "form-visibility.js"} {
		if err := copyNodeRuntimeFile(name, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

const nodeRuntimePreloadScript = `
(function () {
  if (process.env.SILLYGIRL_CONFIG_REGISTER_ONLY === "true") {
    const fs = require("fs");
    const { normalizeConfigSchema, formDefaults, formHelpers, buildUserFormDefinition } = require("./form-schema");
    const expectedPlugin = process.env.SILLYGIRL_EXPECT_PLUGIN_FORM === "true";
    const expectedUser = process.env.SILLYGIRL_EXPECT_USER_FORM === "true";
    const exported = { plugin: null, user: null };
    let finishScheduled = false;
    function finishIfReady() {
      if ((expectedPlugin && !exported.plugin) || (expectedUser && !exported.user)) return;
      const target = process.env.SILLYGIRL_CONFIG_SCHEMA_FILE || "";
      const data = JSON.stringify(exported);
      if (target) fs.writeFileSync(target, data); else console.log("__SILLYGIRL_CONFIG_SCHEMA__" + data);
      process.exit(0);
    }
    function scheduleFinish() { if (finishScheduled) return; finishScheduled = true; process.nextTick(function () { finishScheduled = false; finishIfReady(); }); }
    function PluginForm(schema) { exported.plugin = normalizeConfigSchema(schema); scheduleFinish(); return this; }
    function UserForm(fields) { this.definition = buildUserFormDefinition(fields); exported.user = this.definition; scheduleFinish(); }
    UserForm.prototype.multiple = function (limit) { this.definition.multiple = Math.max(1, Math.trunc(Number(limit) || 1)); scheduleFinish(); return this; };
    UserForm.prototype.keyBy = function (fields) { this.definition.key_by = (Array.isArray(fields) ? fields : [fields]).map(String); scheduleFinish(); return this; };
    const pluginForm = Object.assign(function (schema) { return new PluginForm(schema); }, formHelpers, { defaults: formDefaults });
    const userForm = Object.assign(function (schema) { return new UserForm(schema); }, formHelpers);
    const dummy = new Proxy(function () {}, { get: () => dummy, apply: () => dummy, construct: () => dummy });
    const sg = {
      Adapter: dummy, Bucket: dummy, sender: dummy, container: dummy, console: dummy,
      plugin: { Form: pluginForm },
      user: { Form: userForm, getUserList: async () => [], getUser: async () => null },
      utils: { sleep: async () => {}, version: async () => ({}), restart: async () => ({}), update: async () => ({}), buildCQTag: () => "", parseCQText: () => [], image: url => "[CQ:image,url=" + String(url || "") + "]", video: url => "[CQ:video,url=" + String(url || "") + "]" },
    };
    const Module = require("module");
    const originalLoad = Module._load;
    Module._load = function (request, parent, isMain) {
      if (request === "sillygirl") return sg;
      try {
        return originalLoad.apply(this, arguments);
      } catch (err) {
        if (err && err.code === "MODULE_NOT_FOUND") return dummy;
        throw err;
      }
    };
    return;
  }
  let sg;
  try {
    sg = require(require("path").join(process.cwd(), "node_modules", "sillygirl"));
  } catch (error) {
    try {
      sg = require("sillygirl");
    } catch (_) {
      sg = {};
    }
  }
  const Module = require("module");
  const originalLoad = Module._load;
  Module._load = function (request, parent, isMain) {
    if (request === "sillygirl") return sg;
    return originalLoad.apply(this, arguments);
  };
})();
`
