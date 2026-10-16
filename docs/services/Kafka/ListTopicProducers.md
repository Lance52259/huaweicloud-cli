# ListTopicProducers

查询Topic的当前生产者列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/producers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic
    required    string    path    **参数解释**：
    主题。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询返回记录的数量限制。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示查询该偏移量后面的记录。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka ListTopicProducers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListTopicProducers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Kafka ListTopicProducers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    总条数。
    **取值范围**：
    0~10000。
  producers.[N].producer_address
    string    **参数解释**：
    生产者地址。
    **取值范围**：
    不涉及
  producers.[N].broker_address
    string    **参数解释**：
    broker地址。
    **取值范围**：
    不涉及
  producers.[N].join_time
    integer    **参数解释**：
    加入时间，以Unix时间戳显示。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "producers": [
    {
      "broker_address": "192.0.0.146:9092",
      "join_time": 1687204743328,
      "producer_address": "192.0.0.149:40443"
    },
    {
      "broker_address": "192.0.0.80:9092",
      "join_time": 1687204745939,
      "producer_address": "192.0.0.149:13807"
    },
    {
      "broker_address": "192.0.0.71:9092",
      "join_time": 1687204744934,
      "producer_address": "192.0.0.149:31876"
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
