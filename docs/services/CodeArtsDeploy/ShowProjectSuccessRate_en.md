# ShowProjectSuccessRate

Obtains the application deployment success rate of a specified project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/{{project_id}}/metrics/success-rate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_date
    required    string    query    Specifies the right boundary (included) of the execution start time range, in the format of yyyy-MM-dd. The maximum time range is one year.
  --start_date
    required    string    query    Specifies the left boundary (included) of the execution start time range, in the format of yyyy-MM-dd.
```

## Examples

```bash
hcloud CodeArtsDeploy ShowProjectSuccessRate --cli-profile=profileName --project_id=value --end_date=value --start_date=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success_rate
    string    Success rate.
  project_id
    string    Project ID.
  project_name
    string    Project Name
  start_date
    string    Specifies the left boundary (included) of the start time range for deploying applications, in the format of yyyy-MM-dd.
  end_date
    string    Specifies the right boundary (included) of the start time range for deploying applications, in the format of yyyy-MM-dd.
  task_count
    integer    Number of queried applications.
  record_count
    integer    Number of queried application deployment records.
  success_record_count
    integer    Number of successful application deployment records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_date": "2022-10-26",
  "project_id": "89931e210b214b5892ea833712f0f5e0",
  "project_name": "Happy",
  "record_count": 44,
  "start_date": "2022-01-01",
  "success_rate": "34.09",
  "success_record_count": 15,
  "task_count": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
