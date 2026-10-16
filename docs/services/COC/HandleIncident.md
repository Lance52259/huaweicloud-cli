# HandleIncident

HandleIncident 处理事件单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v2/incidents/{{incident_id}}/actions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --incident_id
    required    string    path    事件单ID
  --action
    required    string    body    动作名称
  --task_id
    required    string    body    任务ID
  --params
    optional    object    body    动作信息
```

## 请求示例

1. 执行 `hcloud COC HandleIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC HandleIncident --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "params": "value",
    "task_id": "value"
  },
  "path": {
    "incident_id": "value"
  }
}
```

```bash
hcloud COC HandleIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
