# DeleteFlinkSqlJobTemplate

This API is used to delete a Flink job template. The template can be deleted even if it is being used by a job.

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the response is successful. Value true indicates success.
  message
    string    Message.
  template.template_id
    integer    Template ID.
```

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
