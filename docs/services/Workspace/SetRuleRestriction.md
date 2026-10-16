# SetRuleRestriction

设置管控规则。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/app-rules/actions/set-rule-restriction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_restrict_rule_switch
    required    boolean    body    应用管控开关，false：关闭，true：打开
  --app_control_mode
    optional    integer    body    应用管控方式，0：禁止列表应用程序运行
  --app_force_kill_proc_switch
    optional    boolean    body    强制kill应用开关，false：关闭，true：打开
  --app_periodic_interval
    optional    integer    body    周期性监控间隔时间，单位分钟
  --app_periodic_switch
    optional    boolean    body    周期性监控开关，false：关闭，true：打开
```

## 请求示例

1. 执行 `hcloud Workspace SetRuleRestriction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace SetRuleRestriction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_control_mode": 1,
    "app_force_kill_proc_switch": true,
    "app_periodic_interval": 1,
    "app_periodic_switch": true,
    "app_restrict_rule_switch": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace SetRuleRestriction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
