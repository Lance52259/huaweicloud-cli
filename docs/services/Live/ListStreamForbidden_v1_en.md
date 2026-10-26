# ListStreamForbidden

This API is used to query disabled streams.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/stream/blocks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    required    string    query    Ingest domain name.
  --app_name
    optional    string    query    Application name. If this parameter is not specified, the disabled streams under all applications for the domain are queried.
  --page
    optional    integer    query    Page number.
    The default value is **0**.
  --size
    optional    integer    query    Number of records on each page.
    
    The value ranges from 1 to 100
    
    The default value is **10**.
  --stream_name
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListStreamForbidden/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListStreamForbidden/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "page": 1,
    "size": 1,
    "stream_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListStreamForbidden/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elements in the query result.
  blocks.[N].app_name
    string    Application name.
  blocks.[N].stream_name
    string    Stream name.
  blocks.[N].resume_time
    string    Time to resume stream push. The format is yyyy-mm-ddThh:mm:ssZ (UTC time). The default value is 7 days. The maximum value is 90 days.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "blocks": [
    {
      "app_name": "live",
      "resume_time": "2018-05-19T21:10:15Z",
      "stream_name": "test_001"
    },
    {
      "app_name": "live",
      "resume_time": "2018-06-12T20:10:10Z",
      "stream_name": "test_002"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
