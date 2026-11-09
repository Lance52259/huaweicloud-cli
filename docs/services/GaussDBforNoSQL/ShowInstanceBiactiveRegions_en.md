# ShowInstanceBiactiveRegions

This API is used to query the regions where an active-active relationship can be created.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/regions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. To obtain the value, call the Querying Instances and Details API. If no instance is available, call the Creating an Instance API to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowInstanceBiactiveRegions --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  region_codes.[N]
    array<string>    **Definition**
    Region where an active-active relationship can be created between two instances.
    Creating an active-active relationship between two instances depends on network configurations and other prerequisites. Even if available regions exist, it does not guarantee that an active-active relationship can be successfully created.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region_codes": [
    "cn-north-4"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
