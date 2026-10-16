# UpdateOpsTraceFeedback

trace数据点赞、点踩

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/observation/traces/{{trace_id}}/feedback`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --trace_id
    required    string    path    trace的id
  --feedback_operation
    required    string    body    like点赞或unlike点踩或cancel取消点赞点踩
  --span_id
    required    string    body    span ID
```

## 请求示例

```bash
hcloud AgentArts UpdateOpsTraceFeedback --cli-profile=profileName --trace_id=value --feedback_operation=value --span_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
