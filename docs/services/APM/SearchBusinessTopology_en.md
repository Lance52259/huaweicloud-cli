# SearchBusinessTopology

This API is used to query the global topology of an application.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/topology/business-search`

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
  --target_business_id
    required    integer    body    Target application ID.
  --direction
    optional    string    body    Direction, which can be left empty.
  --env_tag_list.[N]
    optional    array<integer>    body    Environment tag list, which can be left empty.
  --filter_user
    optional    boolean    body    Filter or not.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchBusinessTopology --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchBusinessTopology --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "direction": "value",
    "end_time": "value",
    "env_tag_list": [
      {}
    ],
    "filter_user": true,
    "start_time": "value",
    "target_business_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchBusinessTopology --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "collector_config": {
    "Mysql": {
      "detail_view_config": {
        "detail_view_item_list": [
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
        "group_by": "db",
        "metric_set": "connection"
      },
      "line_view_config": {
        "filter_prefix": null,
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
        "count": "272",
        "error": "0",
        "rt": "0.09"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "47",
      "from_node": "47",
      "hints": {
        "count": "780",
        "error": "0",
        "rt": "10.28"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4394",
      "from_node": "4394",
      "hints": {
        "count": "694",
        "error": "0",
        "rt": "29.49"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "46",
      "from_node": "46",
      "hints": {
        "count": "843",
        "error": "0",
        "rt": "10.41"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4397",
      "from_node": "4397",
      "hints": {
        "count": "175",
        "error": "0",
        "rt": "41.54"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "48",
      "from_node": "48",
      "hints": {
        "count": "47",
        "error": "0",
        "rt": "39.47"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4396",
      "from_node": "4396",
      "hints": {
        "count": "167",
        "error": "0",
        "rt": "36.15"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Mysql",
      "direction": "out",
      "filter_value": "Mysql",
      "from_node": "51",
      "hints": {
        "count": "97402",
        "error": "14",
        "rt": "1.12"
      },
      "target_env_id": 51,
      "to_node": "Mysql"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "1104",
      "from_node": "1104",
      "hints": {
        "count": "156",
        "error": "0",
        "rt": "0.98"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "913",
      "from_node": "913",
      "hints": {
        "count": "686",
        "error": "0",
        "rt": "64.91"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "3568",
      "from_node": "3568",
      "hints": {
        "count": "563",
        "error": "0",
        "rt": "30.67"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "54",
      "from_node": "54",
      "hints": {
        "count": "682",
        "error": "0",
        "rt": "1.86"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "43",
      "from_node": "43",
      "hints": {
        "count": "409",
        "error": "0",
        "rt": "1.03"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "42",
      "from_node": "42",
      "hints": {
        "count": "401",
        "error": "0",
        "rt": "1.26"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "53",
      "from_node": "53",
      "hints": {
        "count": "1035",
        "error": "0",
        "rt": "3.78"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "45",
      "from_node": "45",
      "hints": {
        "count": "48",
        "error": "0",
        "rt": "31.25"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "55",
      "from_node": "55",
      "hints": {
        "count": "94",
        "error": "0",
        "rt": "1.13"
      },
      "target_env_id": 51,
      "to_node": "51"
    }
  ],
  "node_list": [
    {
      "env_id": 55,
      "node_id": "55",
      "node_name": "apm-task:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 45,
      "node_id": "45",
      "node_name": "apm-api:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 4394,
      "node_id": "4394",
      "node_name": "apm-archive:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 46,
      "node_id": "46",
      "node_name": "apm-store:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 47,
      "node_id": "47",
      "node_name": "apm-store:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 48,
      "node_id": "48",
      "node_name": "apm-api:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 4396,
      "node_id": "4396",
      "node_name": "apm-pu-task:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 4397,
      "node_id": "4397",
      "node_name": "apm-pu-task:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 1104,
      "node_id": "1104",
      "node_name": "apm-deliver:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 3568,
      "node_id": "3568",
      "node_name": "apm-merge:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "Mysql",
      "node_name": "Mysql",
      "node_type": "Mysql"
    },
    {
      "env_id": 913,
      "node_id": "913",
      "node_name": "apm-alarm:cn-east-204",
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
    },
    {
      "env_id": 42,
      "node_id": "42",
      "node_name": "apm-access:cn-east-204-AZ1",
      "node_type": "Env"
    },
    {
      "env_id": 53,
      "node_id": "53",
      "node_name": "apm-master:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 54,
      "node_id": "54",
      "node_name": "apm-front:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 43,
      "node_id": "43",
      "node_name": "apm-access:cn-east-204-AZ2",
      "node_type": "Env"
    }
  ],
  "real_end_time": 1667466896000,
  "real_start_time": 1667465696000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
