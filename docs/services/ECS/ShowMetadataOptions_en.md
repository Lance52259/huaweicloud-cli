# ShowMetadataOptions

This API is used to query specified ECS metadata options.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/metadata-options`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS ShowMetadataOptions --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  http_endpoint
    string    Whether to disable the IMDS service.
  http_tokens
    string    Whether a token is required.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "http_endpoint": "enabled",
  "http_tokens": "required"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
