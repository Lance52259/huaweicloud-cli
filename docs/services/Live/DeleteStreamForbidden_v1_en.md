# DeleteStreamForbidden

This API is used to resume a push stream.

- Service: Live (Live)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/stream/blocks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    query    Application name.
  --domain
    required    string    query    Ingest domain name.
  --stream_name
    required    string    query    Stream name.
```

## Examples

```bash
hcloud Live DeleteStreamForbidden/v1 --cli-profile=profileName --project_id=value --app_name=value --domain=value --stream_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
