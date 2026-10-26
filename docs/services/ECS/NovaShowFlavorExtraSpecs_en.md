# NovaShowFlavorExtraSpecs

This API is used to query the extra_specs value for a specified ECS flavor.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/flavors/{{flavor_id}}/os-extra_specs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    Specifies the flavor ID.
```

## Examples

```bash
hcloud ECS NovaShowFlavorExtraSpecs --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  extra_specs.{*}
    string    Specifies the key-value pair of an ECS flavor.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "extra_specs": {
    "ecs:performancetype": "computingv3",
    "resource_type": "IOoptimizedC3_2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
