# ListBusinessEnv

This API is used to query a region's environments on which URLs are added for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/business-env`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --end_time
    optional    string    body    End time.
  --region
    optional    string    body    Region name.
  --start_time
    optional    string    body    Start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ListBusinessEnv --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListBusinessEnv --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_id": 1,
    "end_time": "value",
    "region": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ListBusinessEnv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "env_entry_list": [
    {
      "env_id": 48,
      "env_name": "apm-api:cn-east-204-az1"
    },
    {
      "env_id": 51,
      "env_name": "config-web:cn-east-204"
    },
    {
      "env_id": 52,
      "env_name": "lubanops-web:cn-east-204"
    },
    {
      "env_id": 295,
      "env_name": "lubanops-api:cn-east-204"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
