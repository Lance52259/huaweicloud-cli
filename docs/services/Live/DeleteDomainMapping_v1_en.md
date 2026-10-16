# DeleteDomainMapping

This API is used to delete the mapping between a streaming domain name and an ingest domain name.

- Service: Live (Live)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/domains_mapping`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pull_domain
    required    string    query    Streaming domain name.
  --push_domain
    required    string    query    Ingest domain name.
```

## Examples

```bash
hcloud Live DeleteDomainMapping/v1 --cli-profile=profileName --project_id=value --pull_domain=value --push_domain=value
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
