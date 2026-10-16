# ListResourceMapping

Querying a Resource Type Mapping

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects/resources-mapping`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud EPS ListResourceMapping --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resource_mapping.{*}
    string    Resource Type Mapping
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_mapping": {
    "app": "privatenumber-application",
    "vpcs": "vpc"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
