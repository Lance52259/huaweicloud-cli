# CreateScheduleRecordTasks

Creates a recording task (based on the specified recording template ID) that starts and ends at a specified time.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/schedule/record/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app
    required    string    body    Application name
  --domain
    required    string    body    Ingest domain name
  --end_time
    required    integer    body    Recording task end time, which is a Unix timestamp. The time you set must be later than both **StartTime** and the current time, and earlier than the current time plus seven days.
  --stream
    required    string    body    Stream name
  --template_id
    required    string    body    Recording template ID. Recording can start only when the template of this ID exists.
  --start_time
    optional    integer    body    Recording task start time, which is a Unix timestamp. If the parameter is left blank, the recording starts immediately. The interval between **EndTime** and **StartTime** cannot exceed 24 hours.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateScheduleRecordTasks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateScheduleRecordTasks/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "string",
    "domain": "string",
    "end_time": 0,
    "start_time": 0,
    "stream": "string",
    "template_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateScheduleRecordTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  task_id
    string    Created task ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "task_id": "42810594c2fc9xxxx36b7784c76a06e8"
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
