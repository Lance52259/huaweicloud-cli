# ListThumbnailDetails

Querying Snapshot Details


- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/thumbnail/details`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --task_id
    required    string    query    Snapshot task ID.
  --limit
    optional    integer    query    Number of records on one page.
  --offset
    optional    integer    query    Query offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListThumbnailDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListThumbnailDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListThumbnailDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of snapshots.
  thumbnail_result.[N].offset
    integer    Time offset of the snapshot in the video, in seconds
  thumbnail_result.[N].url
    string    URL for accessing the snapshot
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "thumbnail_result": [
    {
      "offset": 0,
      "url": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
