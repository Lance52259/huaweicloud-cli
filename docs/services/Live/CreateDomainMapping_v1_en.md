# CreateDomainMapping

This API is used to map a streaming domain name and an ingest domain name.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domains_mapping`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pull_domain
    required    string    body    Streaming domain name.
  --push_domain
    required    string    body    Ingest domain name associated with the streaming domain name.
```

## Examples

```bash
hcloud Live CreateDomainMapping/v1 --cli-profile=profileName --project_id=value --pull_domain=value --push_domain=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pull_domain
    string    Streaming domain name.
  push_domain
    string    Ingest domain name associated with the streaming domain name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pull_domain": "play.example.huawei.com",
  "push_domain": "publish.example.huawei.com"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
