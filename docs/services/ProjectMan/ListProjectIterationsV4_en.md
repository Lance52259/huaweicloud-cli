# ListProjectIterationsV4

Obtain Project Iteration

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/iterations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --include_deleted
    optional    boolean    query    Indicates whether deleted iterations are included. The default value is false, indicating that deleted iterations are not included.
  --updated_time_interval
    optional    string    query    Update iteration time (query start time and query end time).
```

## Examples

```bash
hcloud ProjectMan ListProjectIterationsV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total Iterations
  iterations.[N].description
    string    Indicates the description of the sprint.
  iterations.[N].end_time
    string    Indicates the end date of the sprint.
  iterations.[N].id
    integer    Identifies a sprint.
  iterations.[N].name
    string    Indicates the title of the sprint.
  iterations.[N].begin_time
    string    Indicates the start date of the sprint.
  iterations.[N].status
    string    Iteration Status
  iterations.[N].updated_time
    integer    Iteration update time, which is a long integer timestamp.
  iterations.[N].deleted
    boolean    Indicates whether the iteration has been deleted. The options are false (not deleted) and true (deleted).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "iterations": [
    {
      "begin_time": "2019-10-10",
      "deleted": false,
      "description": "Complete html",
      "end_time": "2019-10-17",
      "id": 9725885,
      "name": "Complete html",
      "status": "0",
      "updated_time": 1640231944000
    }
  ],
  "total": 3
}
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
