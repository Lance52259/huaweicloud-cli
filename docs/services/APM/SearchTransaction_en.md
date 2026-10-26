# SearchTransaction

This API is used to query the list of URL tracing views.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/search`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchTransaction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchTransaction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
