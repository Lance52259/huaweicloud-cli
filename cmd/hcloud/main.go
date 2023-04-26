// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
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
	var err error
	ctx := model.InitializeNewCLIContext()
	util.SetCLIWorkMode(os.Args)
	// 先对入参排序，以便判断是否是configure命令
	cli.ShuffleInputParams(os.Args)
	if err = model.SetDefaultPathAndGlobalMode(ctx.Command, os.Args); err != nil {
		return ctx, err
	}
	if err = cli.CheckDuplicateParam(os.Args); err != nil {
		return ctx, err
	}
	util.RemovePath(filepath.Join(meta.RootPath, "history.log"), filepath.Join(meta.GetMetadataPath(), "custom")+string(os.PathSeparator))
	// 设置可执行文件全路径,记录日志用全路径
	if err = util.SetCliAbsPath(); err != nil {
		return ctx, err
	}
	if err = cli.SetDependencyRequestUrl(); err != nil {
		return ctx, err
	}

	debug.SetTraceback("crash")
	return ctx, cli.SetCliLogger()
}

func main() {
	// 进行命令自动补全
	complete := cli.ParseAutoCompletionForBash()
	ctx, err := initCli()
	if err != nil {
		// 自动补全时，不提示错误信息，避免打印错乱
		if complete == nil {
			util.Errorln(err)
		}
		return
	}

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
	// 首次联网前确认(用户执行configure命令时不确认)
	if !model.IsConfigureCommand(os.Args) && !config.ConfirmAccessToNetwork(ctx.Command.Conf) {
		return
	}

	// 如果Cipher文件存在，检查是否需要更新
	config.UpdateCipher(ctx.Command.Conf)

	cli.ProcessCommand(ctx, os.Args)
}
