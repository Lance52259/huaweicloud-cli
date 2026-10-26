# ListInstanceConsumerGroupMessageOffset

查询消费组消息位点。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/message-offset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎。
  --group
    required    string    path    消费组名称。
  --instance_id
    required    string    path    实例ID。
  --topic
    required    string    query    topic名称。查询消费组消息位点时必填项。
  --limit
    optional    string    query    最大值。
  --offset
    optional    string    query    偏移值。
  --partition
    optional    string    query    分区名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka ListInstanceConsumerGroupMessageOffset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstanceConsumerGroupMessageOffset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "partition": "value",
    "topic": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka ListInstanceConsumerGroupMessageOffset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_message_offsets.[N].partition
    integer    分区
  group_message_offsets.[N].message_current_offset
    integer    消息当前位点
  group_message_offsets.[N].topic
    string    topic名称
  group_message_offsets.[N].message_log_start_offset
    integer    消息开始位点
  group_message_offsets.[N].lag
    integer    剩余可消费消息数，即消息堆积数
  group_message_offsets.[N].message_log_end_offset
    integer    消息结束位点
  group_message_offsets.[N].consumer_id
    string    消费者Id
  group_message_offsets.[N].host
    string    host名称
  group_message_offsets.[N].client_id
    string    客户端Id
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_message_offsets": [
    {
      "client_id": "",
      "consumer_id": "",
      "host": "",
      "lag": 0,
      "message_current_offset": 0,
      "message_log_end_offset": 0,
      "message_log_start_offset": 0,
      "partition": 0,
      "topic": "topic-189717555"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
