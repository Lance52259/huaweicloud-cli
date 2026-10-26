# DeleteMetricOrEventAlarmRule

删除AOM2.0指标类或事件类告警规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v4/{{project_id}}/alarm-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_rules.[N]
    required    array<string>    body    告警规则名称列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
