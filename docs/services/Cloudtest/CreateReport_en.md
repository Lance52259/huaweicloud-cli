# CreateReport

Saving a single customized report

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/versions/{{version_id}}/custom-reports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    Version URI
  --analysis_dim_row
    optional    string    body    Analysis Dimension
  --compare_dim_column
    optional    string    body    Comparison dimension
  --filter.creatorIds
    optional    string    body    Created By
  --filter.endTime
    optional    string    body    End time
  --filter.isAssociateIssue
    optional    string    body    Associated Requirement
  --filter.labelIds
    optional    string    body    Labels
  --filter.moduleIds
    optional    string    body    Levels
  --filter.ownerIds
    optional    string    body    Belonger
  --filter.ranks
    optional    string    body    Levels
  --filter.releaseIds
    optional    string    body    releaseId
  --filter.results
    optional    string    body    The result
  --filter.startTime
    optional    string    body    Start Time
  --filter.status
    optional    string    body    Statuses
  --name
    optional    string    body    Name of the report
  --type
    optional    integer    body    Report type. The options are as follows, 1, home page case library; 2, quality report.
  --workpiece_type
    optional    string    body    Workpiece type (case, case; suite, test suite)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "analysis_dim_row": "name",
    "compare_dim_column": "name",
    "filter": {
      "creatorIds": "1445148",
      "endTime": "2020-09-08 10:42:07",
      "isAssociateIssue": "true",
      "labelIds": "1",
      "moduleIds": "1",
      "ownerIds": "1445148",
      "ranks": "1",
      "releaseIds": "1",
      "results": "1",
      "startTime": "2020-09-08 10:42:07",
      "status": "1"
    },
    "name": "name",
    "type": 0,
    "workpiece_type": "case"
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateReport --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
