# UpdateStreamForbidden

This API is used to modify the attribute of a disabled stream.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/stream/blocks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    body    Application name.
  --domain
    required    string    body    Ingest domain name.
  --stream_name
    required    string    body    Stream name.
  --resume_time
    optional    string    body    Time to resume stream push. The format is yyyy-mm-ddThh:mm:ssZ (UTC time). The default value is 7 days. The maximum value is 90 days.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live UpdateStreamForbidden/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateStreamForbidden/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "play.example.huawei.com",
    "resume_time": "2018-05-19T21:10:15Z",
    "stream_name": "test_001"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live UpdateStreamForbidden/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
