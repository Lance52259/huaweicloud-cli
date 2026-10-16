# ShowKafkaTopicDetail

获取Kafka Topic详细信息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/topics-detail/{{topic}}`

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
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowKafkaTopicDetail --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].topic
    string    **参数解释**：
    Topic名称。 
    **取值范围**：
    不涉及。
  [N].create_time
    integer    **参数解释**：
    创建时间。 
    **取值范围**：
    不涉及。
  [N].partitions.[N].partition
    integer    **参数解释**：
    分区编号。 
    **取值范围**：
    不涉及。
  [N].partitions.[N].leader
    integer    **参数解释**：
    leader副本所在节点的ID。 
    **取值范围**：
    不涉及。
  [N].partitions.[N].replicas.[N]
    array<integer>    **参数解释**：
    副本列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "create_time": 1763447003740,
    "partitions": [
      {
        "leader": 2,
        "partition": 0,
        "replicas": [
          2
        ]
      },
      {
        "leader": 0,
        "partition": 1,
        "replicas": [
          0
        ]
      },
      {
        "leader": 1,
        "partition": 2,
        "replicas": [
          1
        ]
      }
    ],
    "topic": "topic-test"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
