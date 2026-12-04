package storagemigrate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/smallfawn/sillyGirl/core/storage"
)

func TestUpgradeTaskCommands(t *testing.T) {
	planner := pluginUpgradePlan{commands: map[string][]string{
		"node alpha.js": {"node local/alpha.js"},
	}, byID: map[string]string{
		"old-a": "node local/alpha.js",
		"old-b": "python author/beta.py",
	}}
	commands, err := planner.taskCommands("node alpha.js", nil)
	if err != nil || !reflect.DeepEqual(commands, []string{"node local/alpha.js"}) {
		t.Fatalf("bare task: %v, %v", commands, err)
	}
	commands, err = planner.taskCommands("trigger phrase", []string{"old-a", "old-b"})
	if err != nil || !reflect.DeepEqual(commands, []string{"node local/alpha.js", "python author/beta.py"}) {
		t.Fatalf("multi-script task: %v, %v", commands, err)
	}
	if _, err := planner.taskCommands("trigger phrase", []string{"missing"}); err == nil {
		t.Fatal("cannot migrate a reference to an unknown plugin")
	}
}

type migrationTestBucket struct {
	credentialBucket
	name    string
	buckets map[string]*migrationTestBucket
}

func (bucket *migrationTestBucket) Copy(name string) storage.Bucket {
	if bucket.buckets[name] == nil {
		bucket.buckets[name] = &migrationTestBucket{credentialBucket: credentialBucket{values: map[string]string{}}, name: name}
	}
	return bucket.buckets[name]
}

func (bucket *migrationTestBucket) Foreach(visit func([]byte, []byte) error) {
	for key, value := range bucket.values {
		if visit([]byte(key), []byte(value)) != nil {
			return
		}
	}
}

func (bucket *migrationTestBucket) GetName() string {
	return bucket.name
}

func migrationPluginFixture(t *testing.T) (*migrationTestBucket, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "author"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"alpha.js", "author/beta.py"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return &migrationTestBucket{buckets: map[string]*migrationTestBucket{}}, dir
}

func TestUpgradePluginLayout(t *testing.T) {
	root, dir := migrationPluginFixture(t)
	oldID := migrationPluginID("alpha")
	newID := migrationPluginID("local/alpha")
	config := root.Copy("plugin_config_values")
	config.Set2(oldID, `o:{"example":true}`)
	tasks := root.Copy("tasks")
	tasks.Set2("bare", `{"task_id":"bare","command":"node alpha"}`)
	tasks.Set2("multi", `{"task_id":"multi","command":"path\\name","trigger":"","scripts":["`+oldID+`","`+oldID+`","`+migrationPluginID("author/beta")+`"]}`)

	files, updated, err := UpgradePluginLayout(root, dir, true)
	if err != nil || files != 1 || updated != 2 {
		t.Fatalf("preview: files=%d tasks=%d error=%v", files, updated, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "local")); !os.IsNotExist(err) || config.GetString(newID) != "" || !strings.Contains(tasks.GetString("multi"), `"scripts"`) {
		t.Fatal("preview modified plugin files or records")
	}
	files, updated, err = UpgradePluginLayout(root, dir, false)
	if err != nil || files != 1 || updated != 2 {
		t.Fatalf("migration: files=%d tasks=%d error=%v", files, updated, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "local", "alpha.js"))
	if err != nil || string(data) != "alpha.js" || config.GetString(newID) != config.GetString(oldID) {
		t.Fatalf("plugin file or config not migrated: %q, %v", data, err)
	}
	childID := "multi-" + migrationPluginID("python author/beta.py")
	for key, command := range map[string]string{"bare": "node local/alpha.js", "multi": "node local/alpha.js", childID: "python author/beta.py"} {
		value := tasks.GetString(key)
		if !strings.Contains(value, `"command":"`+command+`"`) || strings.Contains(value, `"scripts"`) || (key != "bare" && !strings.Contains(value, `"trigger":"path\\name"`)) {
			t.Fatalf("unexpected task %s: %s", key, value)
		}
	}
	if len(root.buckets["tasks"].values) != 3 {
		t.Fatal("duplicate script entries produced duplicate tasks")
	}
	files, updated, err = UpgradePluginLayout(root, dir, false)
	if err != nil || files != 0 || updated != 0 {
		t.Fatalf("repeated migration: files=%d tasks=%d error=%v", files, updated, err)
	}
}

func TestUpgradePluginLayoutRejectsTaskCollision(t *testing.T) {
	root, dir := migrationPluginFixture(t)
	tasks := root.Copy("tasks")
	tasks.Set2("multi", `{"task_id":"multi","scripts":["`+migrationPluginID("alpha")+`","`+migrationPluginID("author/beta")+`"]}`)
	const existing = `{"command":"node author/other.js"}`
	childID := "multi-" + migrationPluginID("python author/beta.py")
	tasks.Set2(childID, existing)
	for _, dryRun := range []bool{true, false} {
		if _, _, err := UpgradePluginLayout(root, dir, dryRun); err == nil || !strings.Contains(err.Error(), childID) {
			t.Fatalf("dry-run=%v: expected a collision for %s, got %v", dryRun, childID, err)
		}
	}
	if tasks.GetString(childID) != existing {
		t.Fatal("unrelated task was overwritten")
	}
}
