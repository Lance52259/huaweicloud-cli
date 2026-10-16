# ResetMessages

重发消息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/messages/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ROMA ResetMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ResetMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "consumer_key": "value",
    "message_offset": 1,
    "partition": 1,
    "topic": "value"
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

```bash
hcloud ROMA ResetMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
