# CreateResourcePackagesOrder

Creates a resource package order.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/resource-packages/order`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_packages.[N].desktop_resource_spec_code
    required    string    body    Desktop resource spec code.
  --resource_packages.[N].resource_package_name
    required    string    body    Resource package name.
  --resource_packages.[N].resource_spec_code
    required    string    body    Resource spec code.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If this parameter is specified, the enterprise project is specified. If this parameter is not specified, all enterprise projects are applied.
  --extend_param.is_auto_pay
    optional    string    body    Whether to automatically pay. **true**: yes; **false** (default value): no
  --resource_packages.[N].effective_time
    optional    string    body    Effective time.The format is yyyy-MM-ddTHH:mm:ssZ(2025-04-12T17:30:00Z).
  --resource_packages.[N].is_auto_renew
    optional    integer    body    Is automatic renewal enabled.
  --resource_size
    optional    integer    body    Quantity of purchased resource packages.
```

## Examples

1. Run `hcloud Workspace CreateResourcePackagesOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateResourcePackagesOrder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enterprise_project_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    },
    "resource_packages": [
      {
        "desktop_resource_spec_code": "value",
        "effective_time": "value",
        "is_auto_renew": 1,
        "resource_package_name": "value",
        "resource_spec_code": "value"
      }
    ],
    "resource_size": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateResourcePackagesOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned when an order is successfully placed.
  job_id
    string    Task ID, which is returned when an order is successfully placed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
