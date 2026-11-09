# ListOpsSession

查询会话列表

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/sessions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts ListOpsSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsSession --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "filter": [
      {
        "name": "UserId",
        "operator": "equal",
        "value": "000b2b01-6279-4c7a-a4e5-08fdca69cc66"
      }
    ],
    "label_filter": [
      {
        "label_name": "trace_id",
        "label_value": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
        "operator": "equal"
      }
    ],
    "page_no": 1,
    "page_size": 1,
    "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "resource_type": "agent",
    "start_time": "000b2b01-6279-4c7a-a4e5-08fdca69cc66"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts ListOpsSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
