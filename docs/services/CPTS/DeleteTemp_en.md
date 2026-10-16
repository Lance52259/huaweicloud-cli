# DeleteTemp

This API is used to delete a transaction.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    path    Transaction ID.
```

## Examples

```bash
hcloud CPTS DeleteTemp --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    code
  message
    string    message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "CPTS.00000000",
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
