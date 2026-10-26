# ListArtifactoryStorageStatistic

Query storage capacity trend

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/storageinfo/statistic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tenant_id
    required    string    path    Tenant id
  --end_time
    optional    string    query    End time
  --instance_id
    optional    string    query    Instance id
  --repo
    optional    string    query    Repository id
  --start_time
    optional    string    query    Start time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "tenant_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "repo": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N].filesCount
    integer    **Definition**
    Total number of files.
    **Range**
    N/A.
  result.[N].usedSpaceLength
    integer    **Definition**
    Occupied space (in bytes).
    **Range**
    N/A.
  result.[N].usedSpace
    string    **Definition**
    Occupied space.
    **Range**
    N/A.
  result.[N].summaryDate
    string    **Definition**
    Statistics date.
    **Range**
    N/A.
  result.[N].foldersCount
    integer    **Definition**
    Total folders.
    **Range**
    N/A.
  result.[N].itemsCount
    integer    **Definition**
    Total number of files and folders.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "filesCount": 0,
      "foldersCount": 0,
      "itemsCount": 0,
      "summaryDate": "string",
      "usedSpace": "string",
      "usedSpaceLength": 0
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
