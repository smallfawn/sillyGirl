package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/goccy/go-json"
	storagemigrate "github.com/smallfawn/sillyGirl/internal/storage_migrate"
	"github.com/smallfawn/sillyGirl/utils"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "只打印将迁移的数量，不写入存储")
	plugins := flag.Bool("plugins", false, "同时迁移插件目录、插件标识和定时任务")
	flag.Parse()

	pluginsDir := ""
	if *plugins {
		pluginsDir = filepath.Join(utils.GetDataHome(), "plugins")
	}
	root, storageType := storagemigrate.OpenStorage()
	result, err := storagemigrate.Run(root, storageType, *dryRun, pluginsDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	data, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(data))
	if result.Total == 0 {
		fmt.Println("没有发现需要迁移的数据。")
		return
	}
	if *dryRun {
		fmt.Println("dry-run 完成；确认备份后使用相同参数移除 -dry-run 执行迁移。")
		return
	}
	fmt.Println("迁移完成；现在可以启动 sillyGirl。")
}
