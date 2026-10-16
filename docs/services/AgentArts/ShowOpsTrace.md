# ShowOpsTrace

查询调用链详细信息

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/traces/{{trace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --trace_id
    required    string    path    调用链id
```

## 请求示例

```bash
hcloud AgentArts ShowOpsTrace --cli-profile=profileName --trace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  span_list.[N].trace_id
    string    trace id
  span_list.[N].parent_span_id
    string    父span id
  span_list.[N].span_id
    string    spn id
  span_list.[N].span_type
    string    span 类型
  span_list.[N].span_name
    string    span名称
  span_list.[N].status_code
    string    状态码
  span_list.[N].status_message
    string    状态信息
  span_list.[N].input
    string    输入
  span_list.[N].output
    string    输出
  span_list.[N].duration
    integer    时延
  span_list.[N].session_id
    string    会话id
  span_list.[N].tokens
    integer    tokens消耗
  span_list.[N].input_tokens
    integer    输入tokens
  span_list.[N].output_tokens
    integer    输出tokens
  span_list.[N].start_time
    integer    开始时间
  span_list.[N].call_type
    string    触发类型
  span_list.[N].metadata
    string    元数据
  span_list.[N].feedback_operation
    string    点赞点睬, cancel为未点赞，like为点赞，unlike为点睬
  span_list.[N].label.[N].trace_id
    string    调用链id
  span_list.[N].label.[N].span_id
    string    span id
  span_list.[N].label.[N].start
    integer    起始时间
  span_list.[N].label.[N].last_update_time
    integer    更新时间
  span_list.[N].label.[N].label_name
    string    标签名称
  span_list.[N].label.[N].string_value
    string    标签值
  span_list.[N].label.[N].float_value
    string    标签值
  span_list.[N].resource_id
    string    应用id
  span_list.[N].resource_name
    string    应用名称
  span_list.[N].resource_type
    string    应用类型
  span_list.[N].model_name
    string    模型名称
  span_list.[N].is_error
    boolean    是否失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "span_list": [
    {
      "call_type": "debug",
      "duration": 30,
      "feedback_operation": "like",
      "input": 123,
      "input_tokens": 15,
      "is_error": 0,
      "label": [
        {
          "float_value": "212323",
          "label_name": "label",
          "last_update_time": "1719804381000",
          "span_id": "212323",
          "start": "1719804381000",
          "string_value": "212323",
          "trace_id": "212323"
        }
      ],
      "metadata": "string",
      "model_name": "DeepSeek",
      "output": 456,
      "output_tokens": 15,
      "parent_span_id": "3935a3bb4167b503",
      "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "resource_name": "天气助手",
      "resource_type": "agent",
      "session_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "span_id": "3935a3bb4167b503",
      "span_name": "UserInput",
      "span_type": "root",
      "start_time": 1773104973000,
      "status_code": "STATUS_CODE_OK",
      "status_message": "reason is error",
      "tokens": 30,
      "trace_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66"
    }
  ],
  "total": 0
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
