# UpdateFactoryJobName

This API is used to change the name of a job.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/factory/jobs/{{job_name}}/rename`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    WorkSpace ID
  --job_name
    required    string    path    Job Name
  --name
    required    string    body    Job Name
```

## Examples

```bash
hcloud DataArtsStudio UpdateFactoryJobName --cli-profile=profileName --project_id=value --workspace=value --job_name=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Values are true or false
  status_code
    integer    200 indicates successful return
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "status_code": 200
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
