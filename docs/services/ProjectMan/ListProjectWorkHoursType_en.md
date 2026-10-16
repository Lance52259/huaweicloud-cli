# ListProjectWorkHoursType

Query work-hours types of a project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/work-hours-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. By default, 10 records are displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
  --status
    optional    integer    query    Work-hours type status. The data can be queried by 'status'. All work-hours types of the project will be queried by default (without setting 'status'). Set 'status' to 1 for querying the work-hours types in use. Set 'status' to 2 for querying the work-hours types not in use.
```

## Examples

```bash
hcloud ProjectMan ListProjectWorkHoursType --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  work_hours_types.[N].id
    integer    Work-hours type ID
  work_hours_types.[N].name
    string    Work-hours type name
  work_hours_types.[N].status
    integer    Work-hours type status. 1 indicates the work-hours type is in use, 2 indicates the work-hours type is not in use
  total
    integer    Total number of queried work-hours types
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"work_hours_types\": [\n    {\n      \"id\": 21,\n      \"name\": \"R\u0026D design\",\n      \"status\": 1\n    },\n    {\n      \"id\": 22,\n      \"name\": \"Back-end development\",\n      \"status\": 1\n    },\n    {\n      \"id\": 23,\n      \"name\": \"Front-end development(Web)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 24,\n      \"name\": \"Front-end development(applets)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 25,\n      \"name\": \"Front-end development(app)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 26,\n      \"name\": \"Test and Verification\",\n      \"status\": 1\n    },\n    {\n      \"id\": 27,\n      \"name\": \"Defect Repair\",\n      \"status\": 1\n    }\n  ],\n  \"total\": 7\n}"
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
