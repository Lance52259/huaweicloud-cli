# CreateResourcePackagesOrder

Creates a resource package order.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/resource-packages/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateResourcePackagesOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateResourcePackagesOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": "string",
    "extend_param": {
      "is_auto_pay": "string"
    },
    "resource_packages": [
      {
        "desktop_resource_spec_code": "string",
        "effective_time": "string",
        "is_auto_renew": 0,
        "resource_package_name": "string",
        "resource_spec_code": "string"
      }
    ],
    "resource_size": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateResourcePackagesOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
