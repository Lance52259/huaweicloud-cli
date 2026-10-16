# SearchTransactionConfig

This API is used to query the URL tracing configuration list.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/transaction-config-search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --page_no
    required    integer    body    Page number.
  --page_size
    required    integer    body    Number of records on each page.
  --env_id
    optional    integer    body    Environment ID.
```

## Examples

1. Run `hcloud APM SearchTransactionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchTransactionConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "business_id": 1,
    "env_id": 1,
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud APM SearchTransactionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 11,
  "total_page": 2,
  "transaction_config_item_list": [
    {
      "app_name": "lubanops-web",
      "business_id": 6,
      "env_id": 52,
      "env_name": "cn-east-204",
      "id": 36,
      "method": "GET",
      "region": "cn-east-204",
      "type": "Url",
      "url": "/apm2/web/cmdb/business/v1/get-business-detail/{business_id}"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
