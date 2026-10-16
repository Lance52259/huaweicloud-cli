# SearchTransaction

This API is used to query the list of URL tracing views.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --end_time
    required    string    body    End timestamp in milliseconds, for example, **1715916233000**.
  --page_no
    required    integer    body    Page number.
  --region
    required    string    body    Region name.
  --start_time
    required    string    body    Start timestamp in milliseconds, for example, **1715916233000**.
  --env_id
    optional    integer    body    Environment ID.
  --page_size
    optional    integer    body    Number of records on each page.
  --request_id
    optional    string    body    Request ID. Leave this parameter empty for the first query. For pagination query, set this parameter to the value of **result_id** returned in last API calling.
```

## Examples

1. Run `hcloud APM SearchTransaction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchTransaction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "business_id": 1,
    "end_time": "value",
    "env_id": 1,
    "page_no": 1,
    "page_size": 1,
    "region": "value",
    "request_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud APM SearchTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "latest_time": 1667455260000,
  "result_id": "7776f9f2-0294-4305-a291-fc359802bf19",
  "total_count": 1,
  "tx_item_list": [
    {
      "app_id": 175,
      "app_name": "lubanops-api",
      "business_id": 6,
      "env_id": 295,
      "env_name": "cn-east-204",
      "error_count": 0,
      "invoke_count": 369,
      "total_time": 19025,
      "tx_display_name": "/apm2/api/view/trace/v1/span-search : POST",
      "tx_name": "3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
