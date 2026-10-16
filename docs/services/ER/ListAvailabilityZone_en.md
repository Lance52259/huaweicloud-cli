# ListAvailabilityZone

This API is used to query AZs where enterprise routers can be created. An enterprise router can be created only when an AZ is in the available state.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/availability-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    Enterprise router ID
```

## Examples

```bash
hcloud ER ListAvailabilityZone --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": [
    {
      "code": "az1",
      "state": "available"
    },
    {
      "code": "az2",
      "state": "unavailable"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
