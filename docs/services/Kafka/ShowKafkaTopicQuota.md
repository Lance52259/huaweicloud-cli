# ShowKafkaTopicQuota

该接口用于查询Topic级别的流控任务。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-topic-quota`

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
  --keyword
    optional    string    query    **参数解释**：
    查询关键字。
    **约束限制**：
    查询关键字必须以字母开头且只支持大小写字母、中横线、下划线以及数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    每一页显示的流控数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    string    query    **参数解释**：
    页数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    optional    string    query    **参数解释**：
    查询类型。
    **约束限制**：
    查询类型必须以字母开头且只支持大小写字母、中横线、下划线以及数字。
    **取值范围**：
    默认为topic
    **默认取值**：
    topic
```

## 请求示例

1. 执行 `hcloud Kafka ShowKafkaTopicQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ShowKafkaTopicQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": "value",
    "offset": "value",
    "type": "value"
  }
}
```

```bash
hcloud Kafka ShowKafkaTopicQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].topic
    string    Topic名称
  quotas.[N].producer_byte_rate
    integer    生产者速率
  quotas.[N].consumer_byte_rate
    integer    消费者速率
  count
    integer    Topic流控数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "quotas": [
    {
      "consumer-byte-rate": 2048,
      "producer-byte-rate": 1024,
      "topic": "topic-001"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
