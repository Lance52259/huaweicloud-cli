# ListAuthorizableTicketsExternal

查询COC可授权单列表（变更单号、事件单号、warroom和告警）

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/list/authorizable-tickets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --request_params.[N].scope_id
    optional    string    body    scope ID，一般为region id
  --request_params.[N].target_id
    optional    string    body    目标 ID，一般为应用id
  --request_params.[N].type
    optional    string    body    可授权单类型
```

## 请求示例

```bash
hcloud COC ListAuthorizableTicketsExternal --cli-profile=profileName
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
  data.[N]
    array<object>    可授权单信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "begin_time": "string",
      "end_time": "string",
      "level": "string",
      "owner": [
        "user123"
      ],
      "scope_id": "string",
      "status": "open",
      "target_id": "string",
      "ticket_id": "string",
      "ticket_type": "CHANGE",
      "title": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
