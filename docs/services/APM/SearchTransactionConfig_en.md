# SearchTransactionConfig

This API is used to query the URL tracing configuration list.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/transaction-config-search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchTransactionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchTransactionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchTransactionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
