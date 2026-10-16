# ShowCesHierarchy

查询实例在CES的监控层级关系。

- 云服务：RocketMQ（RocketMQ）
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
hcloud RocketMQ ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].name
    string    **参数解释**：
    监控维度名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].metrics.[N]
    array<string>    **参数解释**：
    监控指标名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].key_name.[N]
    array<string>    **参数解释**：
    监控查询使用的key。  
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].dim_router.[N]
    array<string>    **参数解释**：
    监控维度路由。    
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].children.[N].name
    string    **参数解释**：
    子维度名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].children.[N].metrics.[N]
    array<string>    **参数解释**：
    监控指标名称列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].children.[N].key_name.[N]
    array<string>    **参数解释**：
    监控查询使用的key。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dimensions.[N].children.[N].dim_router.[N]
    array<string>    **参数解释**：
    监控维度路由。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instance_ids.[N].name
    string    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  nodes.[N].name
    string    **参数解释**：
    节点名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  nodes.[N].available_zone
    string    **参数解释**：
    可用分区。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  topics.[N].name
    string    **参数解释**：
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  dlq.[N].name
    string    **参数解释**：
    死信队列名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].topics.[N].name
    string    **参数解释**：
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dimensions": [
    {
      "dim_router": [
        "reliablemq_instance_id"
      ],
      "key_name": [
        "instance_ids"
      ],
      "metrics": [
        "instance_produce_msg",
        "instance_consume_msg"
      ],
      "name": "reliablemq_instance_id"
    },
    {
      "dim_router": [
        "reliablemq_instance_id",
        "reliablemq_broker"
      ],
      "key_name": [
        "nodes"
      ],
      "metrics": [
        "broker_produce_msg",
        "broker_consume_msg",
        "broker_produce_rate",
        "broker_consume_rate",
        "broker_total_bytes_in_rate",
        "broker_total_bytes_out_rate",
        "broker_cpu_core_load",
        "broker_disk_usage",
        "broker_memory_usage"
      ],
      "name": "reliablemq_broker"
    },
    {
      "dim_router": [
        "reliablemq_instance_id",
        "reliablemq_topics"
      ],
      "key_name": [
        "topics"
      ],
      "metrics": [
        "topic_produce_msg",
        "topic_consume_msg",
        "topic_produce_rate",
        "topic_consume_rate"
      ],
      "name": "reliablemq_topics"
    },
    {
      "children": [
        {
          "dim_router": [
            "reliablemq_instance_id",
            "reliablemq_groups",
            "reliablemq_groups_topics"
          ],
          "key_name": [
            "groups",
            "topics"
          ],
          "metrics": [
            "group_topic_consume_msg",
            "group_topic_consume_rate",
            "group_topic_accumulation"
          ],
          "name": "reliablemq_groups_topics"
        }
      ],
      "dim_router": [
        "reliablemq_instance_id",
        "reliablemq_groups"
      ],
      "key_name": [
        "groups"
      ],
      "metrics": [
        "group_consume_msg",
        "group_accumulation"
      ],
      "name": "reliablemq_groups"
    },
    {
      "dim_router": [
        "reliablemq_instance_id",
        "reliablemq_dlq_topics"
      ],
      "key_name": [
        "dlq"
      ],
      "metrics": [
        "dlq_accumulation"
      ],
      "name": "reliablemq_dlq_topics"
    }
  ],
  "dlq": [
    {
      "name": "DLQ_group-1"
    },
    {
      "name": "DLQ_group-1000"
    },
    {
      "name": "DLQ_group-2"
    },
    {
      "name": "DLQ_group-3"
    },
    {
      "name": "DLQ_group-4"
    },
    {
      "name": "DLQ_group-5"
    },
    {
      "name": "DLQ_group-6"
    },
    {
      "name": "DLQ_group-7"
    },
    {
      "name": "DLQ_group-8"
    },
    {
      "name": "DLQ_group-9"
    },
    {
      "name": "DLQ_group-dingshi"
    },
    {
      "name": "DLQ_group-shunxu"
    },
    {
      "name": "DLQ_group101010"
    }
  ],
  "groups": [
    {
      "name": "group-shunxu",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-7",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-dingshi",
      "topics": [
        {
          "name": "dingshi"
        }
      ]
    },
    {
      "name": "group-6",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-9",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-8",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-3",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-2",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-5",
      "topics": [
        {
          "name": "dingshi"
        },
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-4",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group101010",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-1000",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    },
    {
      "name": "group-1",
      "topics": [
        {
          "name": "shunxu"
        }
      ]
    }
  ],
  "instance_ids": [
    {
      "name": "af82f7a9-5636-4898-85e4-200fe0fab361"
    }
  ],
  "nodes": [
    {
      "available_zone": "region_ida",
      "name": "broker-0-172-16-0-207"
    }
  ],
  "topics": [
    {
      "name": "dingshi"
    },
    {
      "name": "lala"
    },
    {
      "name": "shunxu"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
