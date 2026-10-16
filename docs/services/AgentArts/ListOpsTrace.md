# ListOpsTrace

查询trace列表

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/traces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    integer    body    结束时间
  --filter.[N].name
    optional    string    body    过滤名
  --filter.[N].operator
    optional    string    body    操作类型,equal,like,not_like,empty,not_empty,greater_than,less_than,in,not_in
  --filter.[N].value
    optional    string    body    过滤值
  --filter_sign
    optional    string    body    连接标识
  --input
    optional    string    body    输入过滤词
  --label.{*}
    optional    string    body    标注的过滤条件
  --label_filter.[N].label_name
    optional    string    body    标签名
  --label_filter.[N].label_value
    optional    string    body    标签值
  --label_filter.[N].operator
    optional    string    body    操作类型,equal,like,not_like,empty,not_empty,greater_than,less_than,in,not_in
  --like
    optional    integer    body    评价
  --output
    optional    string    body    输出过滤词
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页条数
  --resource_id
    optional    string    body    agent id
  --resource_type
    optional    string    body    资源类型
  --session_id
    optional    string    body    会话id
  --span_type
    optional    string    body    span类型
  --start_time
    optional    integer    body    起始时间
  --status_code
    optional    string    body    状态码
  --trace_id
    optional    string    body    调用链id
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsTrace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsTrace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": 1,
    "filter": [
      {
        "name": "value",
        "operator": "value",
        "value": "value"
      }
    ],
    "filter_sign": "value",
    "input": "value",
    "label": {
      "{*}": "value"
    },
    "label_filter": [
      {
        "label_name": "value",
        "label_value": "value",
        "operator": "value"
      }
    ],
    "like": 1,
    "output": "value",
    "page_no": 1,
    "page_size": 1,
    "resource_id": "value",
    "resource_type": "value",
    "session_id": "value",
    "span_type": "value",
    "start_time": 1,
    "status_code": "value",
    "trace_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsTrace --cli-profile=profileName --cli-jsonInput=request.json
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
