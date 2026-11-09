# AddIssueWorkHours

Add work-hours record to an issue

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/issues/{{issue_id}}/work-hours`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Issue ID
  --due_date
    required    string    body    Due date of work-hours. The required format is 'yyyy-MM-dd'.
  --start_date
    required    string    body    Start date of work-hours. The required format is 'yyyy-MM-dd'.
  --work_hours
    required    number    body    Total number of work-hours. (If the work-hours date range spans multiple days, the work-hours value per day will be set to 'total number of work-hours / days')
  --work_hours_type_id
    optional    integer    body    Work-hours type ID. 21: R&D design, 22: backend development, 23: frontend development (Web), 24: frontend development (applet), 25: frontend development (App), 26: test verification, 27: defect rectification, 28: UI design; 29: Meetings, 30: Public Affairs, 31: Training, 32: Research, 33: Others, 34: Replacement Leave
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan AddIssueWorkHours --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan AddIssueWorkHours --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "due_date": "2023-05-15",
    "start_date": "2023-05-15",
    "work_hours": 2,
    "work_hours_type_id": 21
  },
  "path": {
    "issue_id": 1,
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan AddIssueWorkHours --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  added_work_hours.[N].work_hours_id
    string    Work-hours ID
  added_work_hours.[N].issue_id
    integer    Issue ID
  added_work_hours.[N].user_name
    string    User name
  added_work_hours.[N].user_nick_name
    string    User nick name
  added_work_hours.[N].work_date
    string    Work-hours date
  added_work_hours.[N].work_hours
    string    Work-hours number
  added_work_hours.[N].work_hours_type_name
    string    Work-hours type name
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"added_work_hours\": [\n    {\n      \"work_hours_id\": \"7da14cf9f3c111eda5a5fa163ec9f6c1\",\n      \"issue_id\": 123456,\n      \"user_name\": \"user_name\",\n      \"user_nick_name\": \"O_O\",\n      \"work_date\": \"2023-05-15\",\n      \"work_hours\": \"2.0\",\n      \"work_hours_type_name\": \"R\u0026D design\"\n    }\n  ]\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
