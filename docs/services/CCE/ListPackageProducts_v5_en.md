# ListPackageProducts

This API is used to query the package list.

- Service: CCE (CCE)
- API Version: v5
- Request: `GET /v5/package-products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --locale
    optional    string    query    **Definition**
    Language/Region of the user. The system returns the package name that matches **locale**. 
    **Constraints** 
    N/A 
    **Range** 
    - **zh-cn**: Chinese name. 
    - **en-us**: English name, for example, **Autopilot General Computing 1,000 vCPU-hours CPU monthly package**. 
    
    **Default Value** 
    **zh-cn**
```

## Examples

```bash
hcloud CCE ListPackageProducts/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  package_products.[N].product_name
    string    Package name.
  package_products.[N].resource_spec_code
    string    Package specifications.
  package_products.[N].period_type
    string    Period type, for example, **month** (monthly package) or **year** (yearly package).
  package_products.[N].instance_type
    string    Pod type, for example, **general-computing**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "package_products": [
    {
      "instance_type": "general-computing",
      "period_type": "month",
      "product_name": "Autopilot general-computing 1,000 vCPU-hours CPU monthly package",
      "resource_spec_code": "autopilot.default.cpu.1000vCPU-hour.monthly"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
