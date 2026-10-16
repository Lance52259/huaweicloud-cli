# SubscribePackageProducts

Subscribing to a Package

- Service: CCE (CCE)
- API Version: v5
- Request: `POST /v5/package-products/subscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --package_products.[N].resource_spec_code
    required    string    body    **Definition** 
    Package specifications, which can be obtained from the package list API. 
    **Constraints**
    N/A 
    **Range** 
    The package specifications can only be obtained from the package list API. 
    **Default Value** 
    N/A
  --package_products.[N].subscription_num
    required    integer    body    **Definition**
    Number of packages to be subscribed to. 
    **Constraints** 
    N/A 
    **Range** 
    [1-10] 
    **Default Value** 
    **0**
```

## Examples

```bash
hcloud CCE SubscribePackageProducts/v5 --cli-profile=profileName --package_products.[N].resource_spec_code=value --package_products.[N].subscription_num=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  order_id
    string    Order No. generated after a package is subscribed to.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "order_id": "CS2507151708JQ6QD"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
