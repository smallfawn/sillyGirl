package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	proto3assets "github.com/smallfawn/sillyGirl/proto3"
	"github.com/smallfawn/sillyGirl/utils"
)

const pythonMinimumVersion = "3.12"

// pythonConfigPreloadScript mirrors the Node config-registration preload: real
// modules are preferred, while imports that are still absent during the first
// plugin install resolve to an inert placeholder. This lets a top-level
// form call export its schema before declared packages are
// installed, without hiding syntax errors or other runtime exceptions.
const pythonConfigPreloadScript = `
from __future__ import annotations

import importlib.abc
import importlib.util
import ast
import json
import os
import sys
import types

sys.dont_write_bytecode = True

from sillygirl_form import FormFields, build_user_form_definition, normalize_config_schema


class _SillyGirlMissingDependency(str):
    def __new__(cls):
        return super().__new__(cls, "")

    def __getattr__(self, _name):
        return self

    def __call__(self, *_args, **_kwargs):
        return self

    def __getitem__(self, _key):
        return self

    def __iter__(self):
        return iter(())

    def __await__(self):
        async def _done():
            return self
        return _done().__await__()

    def __enter__(self):
        return self

    def __exit__(self, *_args):
        return False

    async def __aenter__(self):
        return self

    async def __aexit__(self, *_args):
        return False

    def __mro_entries__(self, _bases):
        return (object,)


_MISSING_VALUE = _SillyGirlMissingDependency()


class _SillyGirlMissingModule(types.ModuleType):
    def __init__(self, name):
        super().__init__(name)
        self.__path__ = []
        self.__all__ = []

    def __getattr__(self, _name):
        return _MISSING_VALUE


class _SillyGirlMissingImportFinder(importlib.abc.MetaPathFinder, importlib.abc.Loader):
    def find_spec(self, fullname, _path=None, _target=None):
        return importlib.util.spec_from_loader(fullname, self, is_package=True)

    def create_module(self, spec):
        return _SillyGirlMissingModule(spec.name)

    def exec_module(self, _module):
        return None


# Appending keeps built-in, stdlib, local and installed packages authoritative.
# The finder runs only after the normal import machinery found no module.
sys.meta_path.append(_SillyGirlMissingImportFinder())


class _PluginForm(FormFields):
    def __call__(self, schema):
        _exported["plugin"] = normalize_config_schema(schema)
        return self


class _UserForm(FormFields):
    def __call__(self, schema):
        self.definition = build_user_form_definition(schema)
        _exported["user"] = self.definition
        return self
    def multiple(self, limit):
        self.definition["multiple"] = max(1, int(limit or 1))
        return self
    def keyBy(self, fields):
        self.definition["key_by"] = [str(item) for item in (fields if isinstance(fields, (list, tuple)) else [fields])]
        return self


class _Dummy:
    def __init__(self, *_args, **_kwargs): pass
    def __getattr__(self, _name): return self
    def __call__(self, *_args, **_kwargs): return self
    def __getitem__(self, _key): return ""
    def __setitem__(self, _key, _value): return None
    def __iter__(self): return iter(())
    def __await__(self):
        async def _done(): return self
        return _done().__await__()


_exported = {"plugin": None, "user": None}
_plugin_form = _PluginForm()
_user_form = _UserForm()
_dummy = _Dummy()
_sillygirl = types.ModuleType("sillygirl")
_sillygirl.Adapter = _Dummy
_sillygirl.Bucket = _Dummy
_sillygirl.Sender = _Dummy
_sillygirl.plugin = types.SimpleNamespace(Form=_plugin_form)
_sillygirl.user = types.SimpleNamespace(Form=_user_form, getUserList=_dummy, getUser=_dummy)
_sillygirl.sender = _dummy
_sillygirl.container = _dummy
_sillygirl.utils = _dummy
_sillygirl.console = _dummy
sys.modules["sillygirl"] = _sillygirl

if len(sys.argv) != 2:
    raise SystemExit("usage: sillygirl-config-preload.py PLUGIN_PATH")

source_path = sys.argv[1]
source = open(source_path, "r", encoding="utf-8").read()
tree = ast.parse(source, filename=source_path)
def has_form_call(node):
    for child in ast.walk(node):
        if not isinstance(child, ast.Call) or not isinstance(child.func, ast.Attribute) or child.func.attr != "Form":
            continue
        if isinstance(child.func.value, ast.Name) and child.func.value.id in ("plugin", "user"):
            return True
    return False
def defined_names(node):
    names = set()
    targets = []
    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
        names.add(node.name)
    elif isinstance(node, ast.Assign):
        targets = node.targets
    elif isinstance(node, ast.AnnAssign):
        targets = [node.target]
    for target_node in targets:
        for child in ast.walk(target_node):
            if isinstance(child, ast.Name) and isinstance(child.ctx, ast.Store):
                names.add(child.id)
    return names
def loaded_names(node):
    return {child.id for child in ast.walk(node) if isinstance(child, ast.Name) and isinstance(child.ctx, ast.Load)}
form_nodes = [node for node in tree.body if has_form_call(node)]
definitions = {}
for node in tree.body:
    for name in defined_names(node):
        definitions[name] = node
dependencies = set()
pending = set()
for node in form_nodes:
    pending.update(loaded_names(node))
while pending:
    name = pending.pop()
    node = definitions.get(name)
    if node is None or node in dependencies or node in form_nodes:
        continue
    dependencies.add(node)
    pending.update(loaded_names(node))
selected = [node for node in tree.body if isinstance(node, (ast.Import, ast.ImportFrom)) or node in dependencies or node in form_nodes]
exec(compile(ast.Module(body=selected, type_ignores=[]), source_path, "exec"), {"__name__": "__main__"})
target = os.environ.get("SILLYGIRL_CONFIG_SCHEMA_FILE", "")
data = json.dumps(_exported, ensure_ascii=False, separators=(",", ":"))
if target:
    open(target, "w", encoding="utf-8").write(data)
else:
    print("__SILLYGIRL_CONFIG_SCHEMA__" + data)
`

var pythonRuntimeFiles = [...]string{"sillygirl.py", "sillygirl_form.py", "srpc_pb2.py", "srpc_pb2_grpc.py"}

var pythonSillygirlModuleCache sync.Map
var pythonPathEnvCache sync.Map
var pythonCommandCache = struct {
	sync.Mutex
	bin  string
	args []string
}{}

func ensurePythonSillygirlModule() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("SILLYGIRL_PYTHON_PATH")); configured != "" {
		if _, ok := pythonSillygirlModuleCache.Load(configured); ok {
			return configured, nil
		}
		if err := validatePythonRuntimePath(configured); err != nil {
			return "", err
		}
		pythonSillygirlModuleCache.Store(configured, true)
		return configured, nil
	}
	dir := filepath.Join(utils.ExecPath, "language", "python")
	if _, ok := pythonSillygirlModuleCache.Load(dir); ok {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	for _, name := range pythonRuntimeFiles {
		if err := copyPythonRuntimeFile(name, filepath.Join(dir, name)); err != nil {
			return "", err
		}
	}
	pythonSillygirlModuleCache.Store(dir, true)
	return dir, nil
}

func ensurePythonConfigPreload(runtimePath string) (string, error) {
	path := filepath.Join(runtimePath, "sillygirl-config-preload.py")
	if err := writeFileIfChanged(path, []byte(pythonConfigPreloadScript), 0644); err != nil {
		return "", err
	}
	return path, nil
}

func validatePythonRuntimePath(dir string) error {
	for _, name := range pythonRuntimeFiles {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			return fmt.Errorf("Python sillygirl 运行时文件不存在：%s", path)
		}
	}
	return nil
}

func copyPythonRuntimeFile(name, target string) error {
	for _, source := range pythonRuntimeSourceCandidates(name) {
		if err := copyFile(source, target); err == nil {
			return nil
		}
	}
	if data, err := proto3assets.ReadRuntimeFile(name); err == nil {
		return writeFileIfChanged(target, data, 0644)
	}
	return fmt.Errorf("缺少 Python sillygirl 运行时文件：%s", name)
}

func pythonRuntimeSourceCandidates(name string) []string {
	wd, _ := os.Getwd()
	candidates := []string{
		filepath.Join("proto3", name),
		filepath.Join("..", "proto3", name),
		filepath.Join(utils.ExecPath, "proto3", name),
		filepath.Join(filepath.Dir(utils.ExecPath), "proto3", name),
		filepath.Join("/app", "proto3", name),
	}
	if wd != "" {
		candidates = append(candidates, filepath.Join(wd, "proto3", name))
	}
	return dedupeCleanPaths(candidates)
}

func resolvePythonCommand() (string, []string, error) {
	pythonCommandCache.Lock()
	if pythonCommandCache.bin != "" {
		bin := pythonCommandCache.bin
		args := append([]string{}, pythonCommandCache.args...)
		pythonCommandCache.Unlock()
		return bin, args, nil
	}
	pythonCommandCache.Unlock()

	if configured := strings.TrimSpace(os.Getenv("SILLYGIRL_PYTHON_BIN")); configured != "" {
		bin, args := splitCommand(configured)
		if bin == "" {
			return "", nil, errors.New("SILLYGIRL_PYTHON_BIN 为空")
		}
		if isSupportedPythonVersion(pythonCommandVersion(bin, args)) {
			cachePythonCommand(bin, args)
			return bin, args, nil
		}
		return "", nil, fmt.Errorf("SILLYGIRL_PYTHON_BIN 必须指向 Python %s 或更高版本", pythonMinimumVersion)
	}

	candidates := [][]string{
		{"python3.12"},
		{"python3"},
		{"python"},
		{"py", "-3.12"},
	}
	for _, candidate := range candidates {
		bin := candidate[0]
		args := candidate[1:]
		if _, err := exec.LookPath(bin); err != nil {
			continue
		}
		if isSupportedPythonVersion(pythonCommandVersion(bin, args)) {
			cachePythonCommand(bin, args)
			return bin, args, nil
		}
	}
	return "", nil, fmt.Errorf("未找到 Python %s 或更高版本，请安装 Python 或使用 Docker 镜像内置运行时", pythonMinimumVersion)
}

func cachePythonCommand(bin string, args []string) {
	pythonCommandCache.Lock()
	pythonCommandCache.bin = bin
	pythonCommandCache.args = append([]string{}, args...)
	pythonCommandCache.Unlock()
}

func splitCommand(command string) (string, []string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return "", nil
	}
	return parts[0], parts[1:]
}

func pythonCommandVersion(bin string, args []string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	versionArgs := append(append([]string{}, args...), "-c", "import sys; print(f'{sys.version_info.major}.{sys.version_info.minor}')")
	output, err := exec.CommandContext(ctx, bin, versionArgs...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func isSupportedPythonVersion(version string) bool {
	parts := strings.Split(strings.TrimSpace(version), ".")
	if len(parts) < 2 {
		return false
	}
	minParts := strings.Split(pythonMinimumVersion, ".")
	major := utils.Int(parts[0])
	minor := utils.Int(parts[1])
	minMajor := utils.Int(minParts[0])
	minMinor := utils.Int(minParts[1])
	if major != minMajor {
		return major > minMajor
	}
	return minor >= minMinor
}

func pythonPluginPathEnv(runtimePath string) string {
	cacheKey := runtimePath + string(os.PathListSeparator) + os.Getenv("PYTHONPATH")
	if value, ok := pythonPathEnvCache.Load(cacheKey); ok {
		return value.(string)
	}
	items := []string{}
	candidates := append([]string{runtimePath}, pythonPipxSitePackageDirs()...)
	candidates = append(candidates, pythonPackagesDir(), os.Getenv("PYTHONPATH"))
	for _, item := range candidates {
		for _, path := range filepath.SplitList(item) {
			path = strings.TrimSpace(path)
			if path != "" {
				items = append(items, path)
			}
		}
	}
	seen := map[string]bool{}
	paths := []string{}
	for _, item := range items {
		key := strings.ToLower(filepath.Clean(item))
		if seen[key] {
			continue
		}
		seen[key] = true
		paths = append(paths, item)
	}
	value := strings.Join(paths, string(os.PathListSeparator))
	pythonPathEnvCache.Store(cacheKey, value)
	return value
}

func pythonRuntimeEnvVars(runtimePath string) []string {
	env := []string{
		"PYTHONPATH=" + pythonPluginPathEnv(runtimePath),
		"PYTHONUNBUFFERED=1",
	}
	if cacheDir, err := ensurePythonBytecodeCacheDir(); err == nil {
		env = append(env, "PYTHONPYCACHEPREFIX="+cacheDir)
	} else {
		env = append(env, "PYTHONDONTWRITEBYTECODE=1")
	}
	return env
}

func ensurePythonBytecodeCacheDir() (string, error) {
	dir := filepath.Join(pythonPackagesDir(), "pycache")
	return dir, os.MkdirAll(dir, 0755)
}

func registerPythonPluginConfigSchema(path, uuid string) error {
	if strings.TrimSpace(path) == "" || strings.TrimSpace(uuid) == "" {
		return errors.New("插件路径或 UUID 为空")
	}
	bin, args, err := resolvePythonCommand()
	if err != nil {
		return err
	}
	pythonPath, err := ensurePythonSillygirlModule()
	if err != nil {
		return err
	}
	preload, err := ensurePythonConfigPreload(pythonPath)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp("", "sillygirl-python-plugin-schema-*.json")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	temp.Close()
	defer os.Remove(tempPath)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmdArgs := append(append([]string{}, args...), "-u", preload, path)
	cmd := exec.CommandContext(ctx, bin, cmdArgs...)
	cmd.Dir = nodePluginWorkDir(path)
	env := pythonRuntimeEnvVars(pythonPath)
	env = append(env,
		"PLUGIN_ID="+uuid,
		"PLUGIN_CONFIG_JSON="+string(utils.JsonMarshal(getPluginUserConfig(uuid))),
		"SILLYGIRL_CONFIG_REGISTER_ONLY=true",
		"SILLYGIRL_CONFIG_SCHEMA_FILE="+tempPath,
	)
	env = append(env, pluginFormRegistrationEnv(path)...)
	cmd.Env = append(os.Environ(), env...)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("配置注册超时：%v", ctx.Err())
	}
	if err != nil {
		return fmt.Errorf("配置注册脚本执行失败：%v：%s", err, strings.TrimSpace(string(output)))
	}
	data, err := os.ReadFile(tempPath)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return errors.New("插件没有导出配置 schema")
	}
	if err := saveRegisteredPluginForms(uuid, data); err != nil {
		return err
	}
	console.Log("已注册 Python 插件表单 %s (%s)", filepath.Base(path), uuid)
	return nil
}
