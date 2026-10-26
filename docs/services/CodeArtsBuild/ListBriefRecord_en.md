# ListBriefRecord

Obtaining the Brief Build Information of a Specified Project

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/record/brief`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Number of entries displayed on each page. The limit value is less than or equal to 100.
  --[N]
    optional    array<string>    body    build_project_id is the build project ID. It is a 36-digit UUID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ListBriefRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ListBriefRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ListBriefRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].project_id
    string    ID of the project to be queried.
  result.[N].brief_build_record_dtos.[N].id
    string    Build task ID.
  result.[N].brief_build_record_dtos.[N].status
    string    Status.
  result.[N].brief_build_record_dtos.[N].duration
    integer    Build duration.
  result.[N].brief_build_record_dtos.[N].create_time
    string    Creation time.
  result.[N].brief_build_record_dtos.[N].schedule_time
    string    Build assignment time.
  result.[N].brief_build_record_dtos.[N].queued_time
    string    Build queuing duration.
  result.[N].brief_build_record_dtos.[N].start_time
    string    Start time.
  result.[N].brief_build_record_dtos.[N].finish_time
    string    End time.
  result.[N].brief_build_record_dtos.[N].build_duration
    integer    Subtask build duration.
  result.[N].brief_build_record_dtos.[N].pending_duration
    integer    Wait time.
  result.[N].brief_build_record_dtos.[N].project_id
    string    Project ID.
  result.[N].brief_build_record_dtos.[N].build_no
    integer    Build number of the task. It starts at 1 and increments by 1 each time the build task runs.
  result.[N].brief_build_record_dtos.[N].branch
    string    Code branch.
  result.[N].brief_build_record_dtos.[N].revision
    string    commitId
  result.[N].brief_build_record_dtos.[N].trigger_name
    string    Name of the user who triggers the task.
  result.[N].brief_build_record_dtos.[N].daily_build_number
    string    Build ID, which starts from 1 every day.
  error
    object    Error.
  status
    string    Status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {},
  "result": [
    {
      "brief_build_record_dtos": [
        {
          "branch": "master",
          "build_duration": 0,
          "build_no": 227,
          "create_time": "2024-08-31 10:58:02",
          "daily_build_number": "string",
          "duration": 0,
          "finish_time": "2024-08-12T02:31:01+0800",
          "id": "bf44443d-190b-4f21-8f6c-08cf511e8415",
          "pending_duration": 0,
          "project_id": "string",
          "queued_time": "2024-08-12T02:31:01+0800",
          "revision": "e980b883c1590363818225ec649d7cf161f0d49c",
          "schedule_time": "2024-08-12T02:31:01+0800",
          "start_time": "2024-08-12T02:31:01+0800",
          "status": "SCHEDULE_FAILURE",
          "trigger_name": "devcloud_codeci_z00485259_03"
        }
      ],
      "project_id": "string"
    }
  ],
  "status": "success"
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
