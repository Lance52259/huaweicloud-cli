# ShowOpenApiCalledRecords

This API is used to query OpenAPI calling records.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/openapi/called-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --called_url
    optional    string    query    URL of the calling records. Example: /v1/{project_id}/sdg/database/watermark/embed
  --end_time
    optional    integer    query    End time of the calling records (Unix timestamp in milliseconds). Example: 1638515803572
  --limit
    optional    integer    query    Page size. The default value is 1000, and the maximum value is 2000.
  --marker
    optional    string    query    Marker of the next page. This parameter is not required for the first page. You need to set this parameter to a return value in the first page of the query results for the next page.
  --start_time
    optional    integer    query    Start time of the calling records (Unix timestamp in milliseconds). Example: 0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowOpenApiCalledRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowOpenApiCalledRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "called_url": "value",
    "end_time": 1,
    "limit": 1,
    "marker": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ShowOpenApiCalledRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of API calls
  succeed
    integer    Number of successful calls
  failed
    integer    Number of failed calls
  openapi_called_records.[N].user_name
    string    Name of the user that called the APIs
  openapi_called_records.[N].user_id
    string    ID of the user that called the APIs
  openapi_called_records.[N].domain_name
    string    Domain name of the API calls
  openapi_called_records.[N].domain_id
    string    Domain IDs of the API calls
  openapi_called_records.[N].request_url
    string    URL of the API calls
  openapi_called_records.[N].request_method
    string    HTTP request method
  openapi_called_records.[N].response_code
    string    HTTP request code
  openapi_called_records.[N].fail_reason
    string    Failure cause
  openapi_called_records.[N].timestamp
    integer    Time of the calls (Unix timestamp, in milliseconds)
  next_marker
    string    Marker of the next page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed": 0,
  "next_marker": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "openapi_called_records": [
    {
      "domain_id": "xxxxxxxxxxxxxxxxxxx",
      "domain_name": "xxxxxxxxxxxxxxxxx",
      "fail_reason": "",
      "request_method": "POST",
      "request_url": "/v1/xxxxxxxxxxxxxxxxxxxxxxxxxxx/sdg/doc/watermark/embed",
      "response_code": "200",
      "timestamp": 1638427576524,
      "user_id": "xxxxxxxxxxxxxxxxx",
      "user_name": "xxxxxxxxxxxxx"
    }
  ],
  "succeed": 11,
  "total": 11
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
