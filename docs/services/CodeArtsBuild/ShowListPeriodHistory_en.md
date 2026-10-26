# ShowListPeriodHistory

View the build task build history list based on the start time and end time.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/period-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --end_time
    required    string    query    End time of a range. The format is yyyy-MM-dd.
    The interval between the start time and end time cannot exceed 30 days.
  --limit
    required    integer    query    Number of entries displayed on each page. The limit value is less than or equal to 100.
  --offset
    required    integer    query    Pagination number, which indicates that the query starts from this page. The offset is greater than or equal to 0.
  --start_time
    required    string    query    Start time of a range. The format is yyyy-MM-dd.
    The interval between the start time and end time cannot exceed 30 days.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ShowListPeriodHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ShowListPeriodHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ShowListPeriodHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records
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
  history_records.[N].branch
    string    Code Branch
  history_records.[N].commit_id
    string    Indicates the commit ID of the code.
  history_records.[N].commit_message
    string    Submission information entered by a user during code submission. This parameter is valid only when the codehub repository is used.
  history_records.[N].executor
    string    User name of the user who executes the build task.
  history_records.[N].trigger_type
    string    Trigger mode. The options are Manual Trigger, Scheduled Trigger, Code Update Trigger, and Pipeline Trigger.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_records": [
    {
      "branch": "master",
      "build_number": 55,
      "commit_id": "2f37dd494927d2c6259417c58e5faeb72bfe7150",
      "commit_message": "test",
      "end_time": "2020-12-30T17:33:27+08:00",
      "executor": "test",
      "job_id": "f9d6c8466d614a9788e9a0acf6c15f46",
      "record_id": "20201230.1",
      "result": "FAILURE",
      "start_time": "2020-12-30T17:33:11+08:00",
      "trigger_type": "Manual triggering"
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
