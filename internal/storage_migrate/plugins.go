package storagemigrate

import (
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-json"
	"github.com/google/uuid"
	"github.com/smallfawn/sillyGirl/core/storage"
)

type pluginUpgradePlan struct {
	commands map[string][]string
	byID     map[string]string
	renamed  map[string]string
	files    map[string]string
}

func migrationPluginID(identity string) string {
	digest := sha1.Sum([]byte(identity))
	return strings.ReplaceAll(uuid.NewSHA1(uuid.Nil, digest[:]).String(), "-", "_")
}

func (plan pluginUpgradePlan) taskCommands(command string, scripts []string) ([]string, error) {
	runtime, target, ok := strings.Cut(strings.TrimSpace(command), " ")
	if ok && (runtime == "node" || runtime == "python") {
		target = strings.Trim(strings.TrimSpace(target), `"'`)
		target = strings.TrimPrefix(strings.ReplaceAll(target, `\`, "/"), "./")
		extension := ".js"
		if runtime == "python" {
			extension = ".py"
		}
		if target != "" && !strings.HasSuffix(strings.ToLower(target), extension) {
			target += extension
		}
		if publisher, name, qualified := strings.Cut(target, "/"); qualified {
			if publisher != "" && publisher != "." && publisher != ".." && name != "" && name != extension && !strings.Contains(name, "/") {
				return []string{runtime + " " + publisher + "/" + name}, nil
			}
		} else if matches := plan.commands[strings.ToLower(runtime+" "+target)]; len(matches) == 1 {
			return matches, nil
		}
		return nil, fmt.Errorf("无法唯一定位脚本命令 %q", command)
	}
	var commands []string
	seen := make(map[string]bool, len(scripts))
	for _, id := range scripts {
		command, found := plan.byID[id]
		if !found {
			return nil, fmt.Errorf("无法找到任务引用的插件 %q", id)
		}
		if !seen[command] {
			commands = append(commands, command)
			seen[command] = true
		}
	}
	return commands, nil
}

func planPluginUpgrade(dir string) (pluginUpgradePlan, error) {
	plan := pluginUpgradePlan{
		commands: map[string][]string{},
		byID:     map[string]string{},
		renamed:  map[string]string{},
		files:    map[string]string{},
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return plan, nil
	}
	if err != nil {
		return plan, err
	}
	add := func(entry os.DirEntry, publisher string) error {
		name := entry.Name()
		extension := strings.ToLower(filepath.Ext(name))
		if !entry.Type().IsRegular() || strings.HasPrefix(name, ".") || name == "demo.main.js" || (extension != ".js" && extension != ".py") {
			return nil
		}
		runtime := "node"
		if extension == ".py" {
			runtime = "python"
		}
		base := strings.TrimSuffix(name, filepath.Ext(name))
		if publisher == "" {
			publisher = "local"
			destination := filepath.Join(dir, publisher)
			if info, err := os.Lstat(destination); err == nil {
				if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("插件迁移目录不是普通目录：%s", destination)
				}
			} else if !os.IsNotExist(err) {
				return err
			}
			source, target := filepath.Join(dir, name), filepath.Join(dir, publisher, name)
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				return fmt.Errorf("插件目标已存在或无法访问：%s", target)
			}
			oldID := migrationPluginID(base)
			if _, found := plan.renamed[oldID]; found {
				return fmt.Errorf("根目录存在同名插件：%s", base)
			}
			plan.renamed[oldID] = migrationPluginID(publisher + "/" + base)
			plan.byID[oldID] = runtime + " " + publisher + "/" + name
			plan.files[source] = target
		}
		command := runtime + " " + publisher + "/" + name
		id := migrationPluginID(publisher + "/" + base)
		if _, found := plan.byID[id]; found {
			return fmt.Errorf("发布者目录存在同名插件：%s/%s", publisher, base)
		}
		plan.byID[id] = command
		key := strings.ToLower(runtime + " " + name)
		plan.commands[key] = append(plan.commands[key], command)
		return nil
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			if err := add(entry, ""); err != nil {
				return plan, err
			}
			continue
		}
		name := entry.Name()
		if strings.EqualFold(name, "node_modules") || strings.EqualFold(name, "python_packages") || strings.HasPrefix(name, ".") {
			continue
		}
		children, err := os.ReadDir(filepath.Join(dir, name))
		if err != nil {
			return plan, err
		}
		for _, child := range children {
			if err := add(child, name); err != nil {
				return plan, err
			}
		}
	}
	return plan, nil
}

type migrationWrite struct {
	bucket    storage.Bucket
	key       string
	value     string
	overwrite bool
}

func UpgradePluginLayout(root storage.Bucket, dir string, dryRun bool) (int, int, error) {
	plan, err := planPluginUpgrade(dir)
	if err != nil {
		return 0, 0, err
	}
	var writes []migrationWrite
	for _, name := range []string{"plugin_config_schemas", "plugin_config_values", "plugin_user_form_schemas", "plugin_user_form_records", "plugin_user_authorizations", "plugin_open", "plugin_downloads", "plugin_cron_status", "plugin_cron_senders", "plugin_cron_triggers"} {
		bucket := root.Copy(name)
		bucket.Foreach(func(key, value []byte) error {
			parts := strings.Split(string(key), ":")
			position := 0
			if len(parts) > 1 {
				position = 1
			}
			if newID := plan.renamed[parts[position]]; newID != "" && len(value) != 0 {
				parts[position] = newID
				writes = append(writes, migrationWrite{bucket: bucket, key: strings.Join(parts, ":"), value: string(value)})
			}
			return nil
		})
	}
	tasks := root.Copy("tasks")
	var taskError error
	var taskUpdates int
	tasks.Foreach(func(key, value []byte) error {
		if taskError != nil {
			return nil
		}
		var row map[string]json.RawMessage
		if json.Unmarshal(value, &row) != nil || row == nil {
			return nil
		}
		var command string
		_ = json.Unmarshal(row["command"], &command)
		commands, err := plan.taskCommands(command, nil)
		if err != nil {
			taskError = fmt.Errorf("任务 %s：%w", key, err)
			return nil
		}
		if len(commands) == 0 && row["scripts"] != nil {
			var scripts []string
			if err := json.Unmarshal(row["scripts"], &scripts); err != nil {
				taskError = fmt.Errorf("任务 %s 的 scripts 格式无效：%w", key, err)
				return nil
			}
			commands, err = plan.taskCommands(command, scripts)
			if err != nil {
				taskError = fmt.Errorf("任务 %s：%w", key, err)
				return nil
			}
			var trigger string
			_ = json.Unmarshal(row["trigger"], &trigger)
			if strings.TrimSpace(trigger) == "" {
				row["trigger"], _ = json.Marshal(command)
			}
		}
		if len(commands) == 0 || (row["scripts"] == nil && commands[0] == command) {
			return nil
		}
		delete(row, "scripts")
		delete(row, "icons")
		for index := len(commands) - 1; index >= 0; index-- {
			target := commands[index]
			id := string(key)
			if index != 0 {
				id += "-" + migrationPluginID(target)
			}
			row["task_id"], _ = json.Marshal(id)
			row["command"], _ = json.Marshal(target)
			encoded, _ := json.Marshal(row)
			writes = append(writes, migrationWrite{bucket: tasks, key: id, value: string(encoded), overwrite: index == 0})
		}
		taskUpdates++
		return nil
	})
	if taskError != nil {
		return 0, 0, taskError
	}
	seen := make(map[[2]string]bool, len(writes))
	for _, write := range writes {
		target := [2]string{write.bucket.GetName(), write.key}
		if seen[target] {
			return 0, 0, fmt.Errorf("迁移目标重复：%s/%s", target[0], target[1])
		}
		seen[target] = true
		if existing := write.bucket.GetString(write.key); !write.overwrite && existing != "" && existing != write.value {
			return 0, 0, fmt.Errorf("迁移目标已存在：%s/%s", target[0], target[1])
		}
	}
	if !dryRun {
		if len(plan.files) != 0 {
			destination := filepath.Join(dir, "local")
			if err := os.MkdirAll(destination, 0755); err != nil {
				return 0, 0, err
			}
		}
		for _, write := range writes {
			if _, _, err := write.bucket.Set2(write.key, write.value); err != nil {
				return 0, 0, err
			}
		}
		for source, destination := range plan.files {
			if err := os.Rename(source, destination); err != nil {
				return 0, 0, err
			}
		}
	}
	return len(plan.files), taskUpdates, nil
}
