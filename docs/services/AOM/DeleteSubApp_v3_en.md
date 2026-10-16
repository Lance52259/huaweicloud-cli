# DeleteSubApp

This API is used to delete a sub-application.

- Service: AOM (AOM)
- API Version: v3
- Request: `DELETE /v1/sub-applications/{{sub_app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --sub_app_id
    required    string    path    Sub-application ID.
```

## Examples

```bash
hcloud AOM DeleteSubApp/v3 --cli-profile=profileName --sub_app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
