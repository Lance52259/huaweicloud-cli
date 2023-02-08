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
	util.SetCliName()
	// 设置可执行文件全路径  记录日志用全路径
	if err = util.SetCliAbsPath(); err != nil {
		return ctx, err
	}
	if err = model.SetDefaultPathLanguageMataMode(ctx.Command); err != nil {
		return ctx, err
	}

	// 获取config对象失败时，给AgreePrivacy字段赋值
	config.SetAgreePrivacy(ctx.Command.Conf)
	util.RemovePath(filepath.Join(meta.RootPath, "history.log"), filepath.Join(meta.GetMetadataPath(), "custom")+string(os.PathSeparator))
	cli.SetCliIsMutual(os.Args)
	if err = cli.SetDependencyRequestUrl(); err != nil {
		return ctx, err
	}
	cli.SetSupportAndPrivacyStatement(ctx.Command.Conf.Configuration.Language)
	util.SetRequestHeaderLang(ctx.Command.Conf.Configuration.Language)
	debug.SetTraceback("crash")
	return ctx, cli.SetCliLogger()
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

	// 把非参数字段移动到参数前
	cli.ShuffleInputParams(os.Args)
	// 首次联网前确认(用户执行configure命令时不确认)
	if !model.IsConfigureCommand(os.Args) {
		if !config.ConfirmAccessToNetwork(ctx.Command.Conf) {
			return
		}
	}

	// 如果Cipher文件存在，检查是否需要更新
	config.UpdateCipher(ctx.Command.Conf)

	cli.ProcessCommand(ctx, os.Args)
}
