// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package main

import (
	"hwcloudcli/cli"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
)

func initCli() (*model.Context, error) {
	ctx := model.InitializeNewCLIContext()
	util.SetCLIWorkMode(os.Args)
	util.SetCliName()
	// 设置可执行文件全路径  记录日志用全路径
	if err := util.SetCliAbsPath(); err != nil {
		return ctx, err
	}
	err := model.SetDefaultPathLanguageMataMode(ctx.Command)
	if err != nil {
		return ctx, err
	}

	util.RemovePath(filepath.Join(meta.RootPath, "history.log"), filepath.Join(meta.GetMetadataPath(), "custom")+string(os.PathSeparator))
	meta.SetMetaExpireTime()
	cli.SetCliIsMutual(os.Args)
	cli.SetSupportAndPrivacyStatement(ctx.Command.Conf.Language)
	util.SetRequestHeaderLang(ctx.Command.Conf.Language)
	debug.SetTraceback("crash")
	err = cli.SetCliLogger()
	return ctx, err
}

func main() {
	ctx, err := initCli()
	if err != nil {
		util.Errorln(err)
		return
	}

	// 进行命令自动补全
	complete := cli.ParseAutoCompletionForBash()
	if complete != nil {
		completion := complete.AutoCompletion(ctx)
		w := io.Writer(os.Stdout)
		if util.CheckHcloudToolkit() {
			cli.PrintAutoCompleteForToolKit(w, completion, complete.CurrentArgs)
		} else {
			cli.PrintAutoComplete(w, completion, complete.CurrentArgs)
		}
		return
	}

	// 首次联网前确认
	if !cli.ConfirmAccessToNetwork() {
		return
	}

	// 如果文件cipher.json存在，检查是否需要更新
	config.UpdateCipher(ctx.Command.Conf)

	cli.ProcessCommand(ctx, os.Args)
}
