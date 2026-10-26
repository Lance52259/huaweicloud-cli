# ShowListHistory

View the build history list of build task.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --interval
    required    integer    query    Time interval from today (unit is day). The interval must be less than or equal to 30.
  --limit
    required    integer    query    Number of entries displayed on each page. The limit value is less than or equal to 100.
  --offset
    required    integer    query    Pagination number, which indicates that the query starts from this page. The offset is greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ShowListHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ShowListHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "interval": 1,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ShowListHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  history_records.[N].record_id
    string    ID of a build record,which is unique key.
  history_records.[N].job_id
    string    Task ID.
  history_records.[N].build_number
    integer    Build Number
  history_records.[N].start_time
    string    Build Start Time.
  history_records.[N].end_time
    string    Build End Time.
  history_records.[N].result
    string    Build Results
  total
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_records": [
    {
      "build_number": 55,
      "end_time": "2020-12-30T17:33:27+08:00",
      "job_id": "f9d6c8466d614a9788e9a0acf6c15f46",
      "record_id": "20201230.1",
      "result": "FAILURE",
      "start_time": "2020-12-30T17:33:11+08:00"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
