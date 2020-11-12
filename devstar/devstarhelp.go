// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

import "fmt"

func Help() {
    fmt.Println("Usage:")
    fmt.Println("   initializr generate [--name=template_name]        选择一个 DevStar 模板生成代码框架。")
    fmt.Println("   initializr template [--name=template_name]        获取模板列表")
    fmt.Println("   initializr help                                   获取帮助文档")
    fmt.Println("   version                                           获取版本")
    fmt.Println("")
}
