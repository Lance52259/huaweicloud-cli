// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package main

import (
	"io"
	"os"
	"runtime/debug"

	"hwcloudcli/cli"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func initCli() (*model.Context, error) {
	var err error
	ctx := model.NewContext()
	util.SetCLIWorkMode(os.Args)
	// 先对入参排序，以便判断是否是configure命令
	cli.ShuffleInputParams(os.Args)
	if err = model.SetDefaultPathAndGlobalMode(ctx.Command, os.Args); err != nil {
		return ctx, err
	}
	if err = cli.CheckDuplicateParam(os.Args); err != nil {
		return ctx, err
	}

	// 兼容旧版本，相关适配
	cli.Compatible()

	if err = util.SetCliAbsPath(); err != nil {
		return ctx, err
	}
	if err = resource.SetDependencyRequestUrl(); err != nil {
		return ctx, err
	}

	debug.SetTraceback("crash")
	return ctx, cli.SetCliLogger()
}

func main() {
	// 进行命令自动补全
	complete := cli.ParseAutoCompletionForBash()

	// hcopen是本地命令，不依赖网络配置，在完整初始化前路由
	if cli.IsHcopenCommand(os.Args) {
		cli.RunHcopenCommand(os.Args)
		return
	}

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

	cli.ProcessCommand(ctx, os.Args)
}
