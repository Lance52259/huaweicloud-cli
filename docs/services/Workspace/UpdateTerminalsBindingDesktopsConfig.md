# UpdateTerminalsBindingDesktopsConfig

设置终端与桌面绑定的开关配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/terminals/binding-desktops/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tc_bind_switch
    required    string    body    绑定开关，只取值ON或OFF。
  --tc_auto_bind_max
    optional    integer    body    最大绑定数量，默认值为1。
  --tc_auto_bind_switch
    optional    string    body    自动绑定开关，只取值ON或OFF。
```

## 请求示例

```bash
hcloud Workspace UpdateTerminalsBindingDesktopsConfig --cli-profile=profileName --project_id=value --tc_bind_switch=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
