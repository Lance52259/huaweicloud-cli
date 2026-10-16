# ShowDdmJobResult

Obtain information about a task with a specified ID in the DDM task center.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DDM ShowDdmJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created_time": "2018-08-06T10:41:14+0000",
    "end_time": "2018-08-06T16:41:14+0000",
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin09",
      "name": "DDM-test"
    },
    "name": "CreateInstance",
    "process": "60%",
    "status": "Running"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
