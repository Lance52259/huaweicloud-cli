# ResetMessages

重发消息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/messages/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --action_id
    required    string    query    重发类型。当前只支持“resend”。
  --message_offset
    required    number    body    消息偏移量。
  --partition
    required    integer    body    分区。
  --topic
    required    string    body    topic名称。
  --consumer_key
    optional    string    body    应用key。在该消息头中添加一个consumer_key的消息头。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA ResetMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ResetMessages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "consumer_key": "string",
    "message_offset": 0,
    "partition": 0,
    "topic": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA ResetMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic
    string    topic名称。
  partition
    integer    分区。
  message_offset
    integer    消息偏移量。
  consumer_key
    string    应用key。在该消息头中添加一个consumer_key的消息头。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "consumer_key": "keyA",
  "message_offset": 4,
  "partition": 0,
  "topic": "topic-test"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
