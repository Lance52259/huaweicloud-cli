# ListStatistics

This API is used to query tenant-level function statistics.

The statistics include function format, quota and usage, and traffic report.

You can query data in a specific period using the filter and period parameters.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filter
    required    string    query    Parameter filter.
    - monitor_data: Query detailed statistics.
    - monthly_report: Query monthly statistics.
  --limit
    optional    string    query    Maximum number of data records returned in a request. Max.: 500. Default: 100.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
  --option
    optional    string    query    Monthly statistical period. This parameter is valid only when filter is set to monthly_report.
    
    If a value beyond the preceding range is specified, the default value 0 will be used.
    - 0: current month
    - 1: last month
    - 2: last three months
    - 3: last six months
  --period
    optional    string    query    The unit is minute. This parameter must be used together with the filter parameter metric.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "marker": "value",
    "option": "value",
    "period": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count.[N].date
    string    Date.
  count.[N].value
    number    Usage.
  gbs.[N].date
    string    Date.
  gbs.[N].value
    number    Usage.
  gpu_gbs.[N].date
    string    Date.
  gpu_gbs.[N].value
    number    Usage.
  statistics.count.[N].timestamp
    integer    Timestamp.
  statistics.count.[N].value
    number    Value.
  statistics.duration.[N].timestamp
    integer    Timestamp.
  statistics.duration.[N].value
    number    Value.
  statistics.fail_count.[N].timestamp
    integer    Timestamp.
  statistics.fail_count.[N].value
    number    Value.
  statistics.max_duration.[N].timestamp
    integer    Timestamp.
  statistics.max_duration.[N].value
    number    Value.
  statistics.min_duration.[N].timestamp
    integer    Timestamp.
  statistics.min_duration.[N].value
    number    Value.
  statistics.reject_count.[N].timestamp
    integer    Timestamp.
  statistics.reject_count.[N].value
    number    Value.
  statistics.function_error_count.[N].timestamp
    integer    Timestamp.
  statistics.function_error_count.[N].value
    number    Value.
  statistics.system_error_count.[N].timestamp
    integer    Timestamp.
  statistics.system_error_count.[N].value
    number    Value.
  statistics.reserved_instance_num.[N].timestamp
    integer    Timestamp.
  statistics.reserved_instance_num.[N].value
    number    Value.
  statistics.concurrency_num.[N].timestamp
    integer    Timestamp.
  statistics.concurrency_num.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "fail_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "max_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 740
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "min_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 210
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "reject_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
