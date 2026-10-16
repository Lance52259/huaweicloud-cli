# ShowHistoryDetails

API for Obtaining Historical Build Details

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/{{build_number}}/history-details`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_number
    required    integer    path    build task build ID, which starts from 1 and increases by 1 for each build.
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
```

## Examples

```bash
hcloud CodeArtsBuild ShowHistoryDetails --cli-profile=profileName --build_number=1 --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_name
    string    build task Name
  build_number
    integer    Build Number
  project_id
    string    ID of the project where build task resides.
  project_name
    string    Name of the project where the build task is located.
  parameters.{*}
    string    This parameter is of the Map type. An asterisk (*) is returned for sensitive parameter values.
  build_steps.[N].name
    string    Step Name
  build_steps.[N].status
    string    Step status, which is optional. (In running, success succeeds, error fails, and no empty character string is displayed.)
  build_steps.[N].build_time
    integer    Step execution duration, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_number": 5,
  "build_steps": [
    {
      "build_time": 8366,
      "name": "Code checkout",
      "status": "success"
    },
    {
      "build_time": 0,
      "name": "Uploading Software Packages to the Software Release Library",
      "status": ""
    }
  ],
  "job_name": "Test Task 01",
  "parameters": {
    "no_static_limit_param_name": "no_static_limit_param_value_1",
    "no_static_param_name": "no_static_param_value",
    "sentive_param_name": "******",
    "static_limit_param_name": "static_limit_param_value_1",
    "static_param_name": "static_param_value"
  },
  "project_id": "6ecbc5bac7c8442fb3d2563d53c13582",
  "project_name": "test-project"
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
