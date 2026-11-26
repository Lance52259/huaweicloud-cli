# ListFunctionStatistics

This API is used to query metrics of a function in a specified period.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{func_urn}}/statistics/{{period}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --period
    required    string    path    Time range specified to query function execution metrics.
  --func_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph ListFunctionStatistics --cli-profile=profileName --project_id=value --function_urn=value --period=value --func_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count.[N].timestamp
    integer    Timestamp.
  count.[N].value
    number    Value.
  duration.[N].timestamp
    integer    Timestamp.
  duration.[N].value
    number    Value.
  fail_count.[N].timestamp
    integer    Timestamp.
  fail_count.[N].value
    number    Value.
  max_duration.[N].timestamp
    integer    Timestamp.
  max_duration.[N].value
    number    Value.
  min_duration.[N].timestamp
    integer    Timestamp.
  min_duration.[N].value
    number    Value.
  reject_count.[N].timestamp
    integer    Timestamp.
  reject_count.[N].value
    number    Value.
  function_error_count.[N].timestamp
    integer    Timestamp.
  function_error_count.[N].value
    number    Value.
  system_error_count.[N].timestamp
    integer    Timestamp.
  system_error_count.[N].value
    number    Value.
  reserved_instance_num.[N].timestamp
    integer    Timestamp.
  reserved_instance_num.[N].value
    number    Value.
  concurrency_num.[N].timestamp
    integer    Timestamp.
  concurrency_num.[N].value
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
