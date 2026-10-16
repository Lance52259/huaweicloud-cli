# DeleteFlinkSqlJobTemplate

This API is used to delete a Flink job template. The template can be deleted even if it is being used by a job.

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    path    Template ID.
```

## Examples

```bash
hcloud DLI DeleteFlinkSqlJobTemplate --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "Template deleted.",
  "template": {
    "template_id": 2
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.18005",
  "error_msg": "The template does not exist. Select an existing template ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
