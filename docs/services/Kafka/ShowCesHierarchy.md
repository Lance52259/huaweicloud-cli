# ShowCesHierarchy

查询实例在CES的监控层级关系。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/ces-hierarchy`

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
```

## 请求示例

```bash
hcloud Kafka ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].name
    string    **参数解释**：
    监控维度名称。
    **取值范围**：
    不涉及。
  dimensions.[N].metrics.[N]
    array<string>    **参数解释**：
    监控指标名称。
  dimensions.[N].key_name.[N]
    array<string>    **参数解释**：
    监控查询使用的key。
  dimensions.[N].dim_router.[N]
    array<string>    **参数解释**：
    监控维度路由。
  dimensions.[N].children.[N].name
    string    **参数解释**：
    子维度名称。
    **取值范围**：
    不涉及。
  dimensions.[N].children.[N].metrics.[N]
    array<string>    **参数解释**：
    监控指标名称列表。
    **取值范围**：
    不涉及。
  dimensions.[N].children.[N].key_name.[N]
    array<string>    **参数解释**：
    监控查询使用的key。
  dimensions.[N].children.[N].dim_router.[N]
    array<string>    **参数解释**：
    监控维度路由。
  instance_ids.[N].name
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  nodes.[N].name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  queues.[N].name
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  queues.[N].partitions.[N].name
    string    **参数解释**：
    分区名称。
    **取值范围**：
    不涉及。
  groups.[N].name
    string    **参数解释**：
    消费组名称。
    **取值范围**：
    不涉及。
  groups.[N].queues.[N].name
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  groups.[N].queues.[N].partitions.[N].name
    string    **参数解释**：
    分区名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dimensions": [
    {
      "dim_router": [
        "kafka_instance_id"
      ],
      "key_name": [
        "instance_ids"
      ],
      "metrics": [
        "current_partitions",
        "current_topics",
        "group_messages"
      ],
      "name": "kafka_instance_id"
    },
    {
      "dim_router": [
        "kafka_instance_id",
        "kafka_broker"
      ],
      "key_name": [
        "nodes"
      ],
      "metrics": [
        "broker_data_size",
        "broker_messages_in_rate",
        "broker_bytes_out_rate",
        "broker_bytes_in_rate",
        "broker_produce_mean",
        "broker_fetch_mean"
      ],
      "name": "kafka_broker"
    },
    {
      "dim_router": [
        "kafka_instance_id",
        "kafka_rest"
      ],
      "key_name": [
        "nodes"
      ],
      "metrics": [
        "rest_produce_success",
        "rest_produce_failed",
        "rest_produce_latency",
        "rest_produce_msg_num",
        "rest_produce_flow",
        "rest_consume_success",
        "rest_consume_failed",
        "rest_consume_latency",
        "rest_consume_msg_num",
        "rest_consume_flow",
        "rest_commit_success",
        "rest_commit_failed",
        "rest_commit_latency",
        "rest_commit_msg_num",
        "rest_commit_flow"
      ],
      "name": "kafka_rest"
    },
    {
      "children": [
        {
          "dim_router": [
            "kafka_instance_id",
            "kafka_topics",
            "kafka_partitions"
          ],
          "key_name": [
            "queues",
            "partitions"
          ],
          "metrics": [
            "produced_messages",
            "partition_messages"
          ],
          "name": "kafka_partitions"
        }
      ],
      "dim_router": [
        "kafka_instance_id",
        "kafka_topics"
      ],
      "key_name": [
        "queues"
      ],
      "metrics": [
        "topic_data_size",
        "topic_messages_in_rate",
        "topic_bytes_out_rate",
        "topic_bytes_in_rate",
        "topic_messages"
      ],
      "name": "kafka_topics"
    },
    {
      "dim_router": [
        "kafka_instance_id",
        "kafka_groups",
        "kafka_groups_topics",
        "kafka_groups_partitions"
      ],
      "key_name": [
        "groups",
        "queues",
        "partitions"
      ],
      "metrics": [
        "messages_consumed",
        "messages_remained"
      ],
      "name": "kafka_groups_partitions"
    }
  ],
  "groups": [
    {
      "name": "test-consumer-group",
      "queues": [
        {
          "name": "mytest",
          "partitions": [
            {
              "name": "0"
            },
            {
              "name": "1"
            },
            {
              "name": "2"
            }
          ]
        }
      ]
    }
  ],
  "instance_ids": [
    {
      "name": "68f3f6a0-3741-453b-bda9-a6ff6b5bb6f7"
    }
  ],
  "nodes": [
    {
      "name": "broker-0"
    },
    {
      "name": "broker-1"
    },
    {
      "name": "broker-2"
    }
  ],
  "queues": [
    {
      "name": "aaaa",
      "partitions": [
        {
          "name": "0"
        }
      ]
    },
    {
      "name": "mytest",
      "partitions": [
        {
          "name": "0"
        },
        {
          "name": "1"
        },
        {
          "name": "2"
        }
      ]
    },
    {
      "name": "topic-84234378",
      "partitions": [
        {
          "name": "0"
        },
        {
          "name": "1"
        },
        {
          "name": "2"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
