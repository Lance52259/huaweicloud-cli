# ShowCesHierarchy

This API is used to query Kafka instance monitoring dimensions.

- Service: Kafka (Kafka)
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
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud Kafka ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].name
    string    **Definition**:
    Monitoring dimension name.
    **Range**:
    N/A
  dimensions.[N].metrics.[N]
    array<string>    **Definition**:
    Metric name.
  dimensions.[N].key_name.[N]
    array<string>    **Definition**:
    Key used for monitoring query.
  dimensions.[N].dim_router.[N]
    array<string>    **Definition**:
    Monitoring dimension route.
  dimensions.[N].children.[N].name
    string    **Definition**:
    Secondary dimension name.
    **Range**:
    N/A
  dimensions.[N].children.[N].metrics.[N]
    array<string>    **Definition**:
    Metrics on the secondary dimension.
    **Range**:
    N/A
  dimensions.[N].children.[N].key_name.[N]
    array<string>    **Definition**:
    Key used for monitoring query.
  dimensions.[N].children.[N].dim_router.[N]
    array<string>    **Definition**:
    Monitoring dimension route.
  instance_ids.[N].name
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  nodes.[N].name
    string    **Definition**
    Node name.
    **Range**
    N/A
  queues.[N].name
    string    **Definition**
    Topic name.
    **Range**
    N/A
  queues.[N].partitions.[N].name
    string    **Definition**
    Partition name.
    **Range**
    N/A
  groups.[N].name
    string    **Definition**
    Consumer group name.
    **Range**
    N/A
  groups.[N].queues.[N].name
    string    **Definition**
    Topic name.
    **Range**
    N/A
  groups.[N].queues.[N].partitions.[N].name
    string    **Definition**
    Partition name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
