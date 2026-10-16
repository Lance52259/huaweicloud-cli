# DeleteMetricOrEventAlarmRule

删除AOM2.0指标类或事件类告警规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v4/{{project_id}}/alarm-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_rules.[N]
    required    array<string>    body    告警规则名称列表。
```

## 请求示例

1. 执行 `hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_rules": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_message
    string    错误信息。
  resources.[N].alarm_rule_name
    string    告警规则名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "200",
  "error_message": "success",
  "resources": [
    {
      "alarm_rule_name": "aom_alarm_rule"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02024016",
  "error_msg": "delete alarm rule name is empty",
  "trace_id": ""
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
