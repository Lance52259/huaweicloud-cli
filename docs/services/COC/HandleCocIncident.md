# HandleCocIncident

HandleCocIncident 处理事件单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/incident/handle`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --incident_num
    required    string    body    事件单号
  --operate_key
    required    string    body    操作类型
  --operator
    required    string    body    操作人ID
  --parameter.{*}
    optional    object    body    入参
```

## 请求示例

1. 执行 `hcloud COC HandleCocIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC HandleCocIncident --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "incident_num": "value",
    "operate_key": "value",
    "operator": "value",
    "parameter": {
      "{*}": "value"
    }
  }
}
```

```bash
hcloud COC HandleCocIncident --cli-profile=profileName --cli-jsonInput=request.json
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
  data
    object    HandleExternalIncidentResponseData
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {},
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
