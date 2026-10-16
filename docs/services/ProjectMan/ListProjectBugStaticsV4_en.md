# ListProjectBugStaticsV4

Obtains bug statistics by module.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/bug-statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ProjectMan ListProjectBugStaticsV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bug_statistics.[N].critical_num
    integer    Indicates the number of critical bugs.
  bug_statistics.[N].defect_index
    number    DI
  bug_statistics.[N].module
    string    Module
  bug_statistics.[N].normal_num
    integer    Indicates the number of minor bugs.
  bug_statistics.[N].serious_num
    integer    Number of Major Defects
  bug_statistics.[N].tip_num
    integer    Indicates the number of trivial bugs.
  bug_statistics.[N].total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bug_statistics": [
    {
      "critical_num": 0,
      "defect_index": 1,
      "module": "Statistical Score",
      "normal_num": 1,
      "serious_num": 0,
      "tip_num": 0,
      "total": 1
    }
  ]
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
