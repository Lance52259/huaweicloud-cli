# ShowEtlData

Query the contents of a specified table

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/testhub/etl/query-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    body    Page size, maximum value 1000
  --offset
    required    integer    body    offset
  --schema_no
    required    string    body    schema number
  --table_name
    required    string    body    Table name to be synchronized
  --end_time
    optional    string    body    end time
  --filter_time_field
    optional    string    body    Fields used for time period filtering
  --is_bak
    optional    string    body    Is it bak table data
  --sort_field
    optional    string    body    The field used for time sorting. If not specified, the default is to sort by update time.
  --start_time
    optional    string    body    start time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowEtlData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowEtlData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "2019-05-09T10:35:00+08:00",
    "filter_time_field": "tmssUpdateTime",
    "is_bak": "false",
    "limit": 100,
    "offset": 0,
    "schema_no": "1",
    "sort_field": "LASTMODIFIED",
    "start_time": "2019-05-09T10:35:00+08:00",
    "table_name": "TestItemData"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowEtlData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value
    string    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
