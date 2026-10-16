# ShowFunctionMetrics

This API is used to query the instance traffic metrics of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{func_urn}}/slareports/{{period}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --func_urn
    required    string    path    Function URN. For details, see the function model description.
  --period
    required    string    path    Interval (min)
```

## Examples

```bash
hcloud FunctionGraph ShowFunctionMetrics --cli-profile=profileName --project_id=value --func_urn=value --period=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  concurrency_num.[N].timestamp
    integer    Timestamp.
  concurrency_num.[N].value
    number    Value.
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
  function_error_count.[N].timestamp
    integer    Timestamp.
  function_error_count.[N].value
    number    Value.
  system_error_count.[N].timestamp
    integer    Timestamp.
  system_error_count.[N].value
    number    Value.
  instance_num.[N].timestamp
    integer    Timestamp.
  instance_num.[N].value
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
  reserved_instance_num.[N].timestamp
    integer    Timestamp.
  reserved_instance_num.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "concurrency_num": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    }
  ],
  "count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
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
    }
  ],
  "fail_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "function_error_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "instance_num": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "max_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "min_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "reject_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "reserved_instance_num": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ],
  "system_error_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
