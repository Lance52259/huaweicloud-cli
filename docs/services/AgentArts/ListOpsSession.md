# ListOpsSession

查询会话列表

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    integer    body    时间戳
  --filter.[N].name
    optional    string    body    过滤名
  --filter.[N].operator
    optional    string    body    操作类型,equal,like,not_like,empty,not_empty,greater_than,less_than,in,not_in
  --filter.[N].value
    optional    string    body    过滤值
  --label_filter.[N].label_name
    optional    string    body    标签名
  --label_filter.[N].label_value
    optional    string    body    标签值
  --label_filter.[N].operator
    optional    string    body    操作类型,equal,like,not_like,empty,not_empty,greater_than,less_than,in,not_in
  --page_no
    optional    integer    body    页面序号
  --page_size
    optional    integer    body    单页大小
  --resource_id
    optional    string    body    资源id
  --resource_type
    optional    string    body    资源类型
  --start_time
    optional    integer    body    时间戳
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsSession --skeleton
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
    "label_filter": [
      {
        "label_name": "value",
        "label_value": "value",
        "operator": "value"
      }
    ],
    "page_no": 1,
    "page_size": 1,
    "resource_id": "value",
    "resource_type": "value",
    "start_time": 1
  }
}
```

```bash
hcloud AgentArts ListOpsSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  session_list.[N].session_id
    string    会话id
  session_list.[N].latency
    number    耗时
  session_list.[N].tokens
    number    tokens消耗
  session_list.[N].input_tokens
    number    input tokens消耗
  session_list.[N].output_tokens
    number    output tokens消耗
  session_list.[N].trace_num
    number    trace数
  session_list.[N].user_id
    string    用户id
  session_list.[N].call_type
    string    模式
  session_list.[N].start_time
    integer    时间戳
  session_list.[N].domain_id
    string    租户domainId
  session_list.[N].resource_id
    string    资源id
  session_list.[N].resource_name
    string    资源名称
  session_list.[N].resource_type
    string    资源类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "session_list": [
    {
      "call_type": "debug",
      "domain_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "input_tokens": 1200,
      "latency": 10,
      "output_tokens": 1200,
      "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "resource_name": "天气查询助手",
      "resource_type": "agent",
      "session_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "start_time": 1773104973000,
      "tokens": 1200,
      "trace_num": 10,
      "user_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66"
    }
  ],
  "total": 10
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
