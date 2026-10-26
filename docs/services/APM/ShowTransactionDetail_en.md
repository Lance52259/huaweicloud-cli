# ShowTransactionDetail

This API is used to query the details about a URL tracing view.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --end_time
    required    string    body    End timestamp, in milliseconds.
  --start_time
    required    string    body    Start timestamp, in milliseconds.
  --tx_name
    required    string    body    Transaction name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowTransactionDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowTransactionDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "start_time": "value",
    "tx_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowTransactionDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tx_line_list": [
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 364,
      "rt": 28.065934065934066,
      "tx_from_node": "54",
      "tx_to_node": "48",
      "type": "HttpClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 359,
      "rt": 18.08635097493036,
      "tx_from_node": "48",
      "tx_to_node": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "type": "EsRestClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 365,
      "rt": 49.87123287671233,
      "tx_from_node": "295",
      "tx_to_node": "54",
      "type": "HttpClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 48,
      "rt": 2.3541666666666665,
      "tx_from_node": "54",
      "tx_to_node": "11.108.242.168:3306:apm2_region",
      "type": "Mysql"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 359,
      "rt": 19.220055710306408,
      "tx_from_node": "54",
      "tx_to_node": "48",
      "type": "Url"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 365,
      "rt": 50.92876712328767,
      "tx_from_node": "user",
      "tx_to_node": "295",
      "type": "Url"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 364,
      "rt": 29.354395604395606,
      "tx_from_node": "295",
      "tx_to_node": "54",
      "type": "Url"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 58,
      "rt": 0.5862068965517241,
      "tx_from_node": "295",
      "tx_to_node": "11.108.243.78:3306:apm2_cmdb",
      "type": "Mysql"
    }
  ],
  "tx_node_list": [
    {
      "tx_env_id": 48,
      "tx_node_id": "48",
      "tx_node_name": "apm-api:cn-east-204-az1",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "11.108.243.78:3306:apm2_cmdb",
      "tx_node_name": "11.108.243.78:3306:apm2_cmdb",
      "tx_node_type": "Mysql"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "user",
      "tx_node_name": "user",
      "tx_node_type": "user"
    },
    {
      "tx_env_id": 295,
      "tx_node_id": "295",
      "tx_node_name": "lubanops-api:cn-east-204",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "11.108.242.168:3306:apm2_region",
      "tx_node_name": "11.108.242.168:3306:apm2_region",
      "tx_node_type": "Mysql"
    },
    {
      "tx_env_id": 54,
      "tx_node_id": "54",
      "tx_node_name": "apm-front:cn-east-204",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "tx_node_name": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "tx_node_type": "EsRestClient"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
