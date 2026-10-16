# ShowCesHierarchy

This API is used to query instance monitoring dimensions.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/ces-hierarchy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].name
    string    **Definition**
    Monitoring dimension name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].metrics.[N]
    array<string>    **Definition**
    Metric name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].key_name.[N]
    array<string>    **Definition**
    Key used for monitoring query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].dim_router.[N]
    array<string>    **Definition**
    Monitoring dimension route.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].children.[N].name
    string    **Definition**
    Secondary dimension name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].children.[N].metrics.[N]
    array<string>    **Definition**
    List of monitoring metric names.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].children.[N].key_name.[N]
    array<string>    **Definition**
    Key used for monitoring query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dimensions.[N].children.[N].dim_router.[N]
    array<string>    **Definition**
    Monitoring dimension route.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instance_ids.[N].name
    string    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].name
    string    **Definition**
    Node name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].available_zone
    string    **Definition**
    AZ.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  dlq.[N].name
    string    **Definition**
    Dead letter queue name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].topics.[N].name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
