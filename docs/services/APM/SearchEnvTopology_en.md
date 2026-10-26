# SearchEnvTopology

This API is used to query the topology of a component environment.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/topology/env-search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --end_time
    required    string    body    End time.
  --start_time
    required    string    body    Start time.
  --target_env_id
    required    integer    body    Environment ID.
  --direction
    optional    string    body    Direction, which can be left empty.
  --filter_user
    optional    boolean    body    Filter or not.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchEnvTopology --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchEnvTopology --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "direction": "value",
    "end_time": "value",
    "filter_user": true,
    "start_time": "value",
    "target_env_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchEnvTopology --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "collector_config": {
    "HttpClient": {
      "detail_view_config": null,
      "line_view_config": {
        "filter_prefix": "envId=",
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(invokeCount)"
          },
          {
            "as": "rt",
            "function": "SUM(totalTime)/SUM(invokeCount)"
          },
          {
            "as": "errorCount",
            "function": "SUM(errorCount)"
          }
        ],
        "metric_set": "hostInvocation"
      }
    },
    "KafkaConsumer": {
      "detail_view_config": {
        "detail_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordConsumedTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(bytesConsumedTotal)"
          }
        ],
        "group_by": "topic",
        "metric_set": "topic"
      },
      "line_view_config": {
        "filter_prefix": null,
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordConsumedTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(bytesConsumedTotal)"
          }
        ],
        "metric_set": "total"
      }
    },
    "KafkaProducer": {
      "detail_view_config": {
        "detail_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordSendTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(byteTotal)"
          }
        ],
        "group_by": "topic",
        "metric_set": "topic"
      },
      "line_view_config": {
        "filter_prefix": null,
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordSendTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(byteTotal)"
          }
        ],
        "metric_set": "total"
      }
    },
    "Url": {
      "detail_view_config": null,
      "line_view_config": {
        "filter_prefix": "clusterId=",
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(invokeCount)"
          },
          {
            "as": "rt",
            "function": "SUM(totalTime)/SUM(invokeCount)"
          },
          {
            "as": "errorCount",
            "function": "SUM(errorCount)"
          }
        ],
        "metric_set": "user"
      }
    }
  },
  "line_list": [
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "user",
      "from_node": "user",
      "hints": {
        "count": "680",
        "error": "0",
        "rt": "0.09"
      },
      "target_env_id": 4394,
      "to_node": "4394"
    },
    {
      "collector": "HttpClient",
      "direction": "out",
      "filter_value": "51",
      "from_node": "4394",
      "hints": {
        "count": "668",
        "error": "0",
        "rt": "33.27"
      },
      "target_env_id": 4394,
      "to_node": "51"
    },
    {
      "collector": "KafkaConsumer",
      "direction": "in",
      "filter_value": "Kafka",
      "from_node": "Kafka",
      "hints": {
        "bytes": "-1448635860",
        "count": "4163226"
      },
      "target_env_id": 4394,
      "to_node": "4394"
    },
    {
      "collector": "KafkaProducer",
      "direction": "out",
      "filter_value": "Kafka",
      "from_node": "4394",
      "hints": {
        "bytes": "0",
        "count": "0"
      },
      "target_env_id": 4394,
      "to_node": "Kafka"
    },
    {
      "collector": "HttpClient",
      "direction": "out",
      "filter_value": "1927",
      "from_node": "4394",
      "hints": {
        "count": "170",
        "error": "0",
        "rt": "41.64"
      },
      "target_env_id": 4394,
      "to_node": "1927"
    }
  ],
  "node_list": [
    {
      "env_id": 4394,
      "node_id": "4394",
      "node_name": "apm-archive:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "Kafka",
      "node_name": "Kafka",
      "node_type": "Kafka"
    },
    {
      "env_id": 1927,
      "node_id": "1927",
      "node_name": "config-web:cn-southwest-204",
      "node_type": "Env"
    },
    {
      "env_id": 51,
      "node_id": "51",
      "node_name": "config-web:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "user",
      "node_name": "user",
      "node_type": "Env"
    }
  ],
  "real_end_time": 1667466458000,
  "real_start_time": 1667465258000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
