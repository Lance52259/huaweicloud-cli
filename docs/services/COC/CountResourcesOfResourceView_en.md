# CountResourcesOfResourceView

Query the total number of resources aggregated in the CMDB cross-account resource view.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resource/views/resources/count`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --view_id
    required    string    query    view id.
  --provider
    optional    string    query    cloud service name.
  --type
    optional    string    query    resource type name.
```

## Examples

```bash
hcloud COC CountResourcesOfResourceView --cli-profile=profileName --view_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    integer    Number of cloud resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
