# ListResourcePackages

Lists pay-per-use resource packages.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/products/resource-packages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --resource_spec_code
    optional    string    query    Specification code of resources in the resource package.
```

## Examples

```bash
hcloud Workspace ListResourcePackages --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  desktop_resource_packages.[N].cloud_service_type
    string    Cloud service type.
  desktop_resource_packages.[N].resource_type
    string    Resource type.
  desktop_resource_packages.[N].resource_spec_code
    string    Resource specification code.
  desktop_resource_packages.[N].package_type
    string    Specifications.
  desktop_resource_packages.[N].cpu
    string    CPU.
  desktop_resource_packages.[N].architecture
    string    Product architecture, Arm or x86.
  desktop_resource_packages.[N].memory
    string    Memory.
  desktop_resource_packages.[N].domain_ids.[N]
    array<string>    ID of the dedicated domain (**domainId**) supported by the product package.
  desktop_resource_packages.[N].name.{*}
    string    Product name <Language. Product description in each supported language>.
  desktop_resource_packages.[N].description.{*}
    string    Product description <Language. The product name in each language>.
  desktop_resource_packages.[N].resource_packages.[N].resource_spec_code
    string    Resource specification code.
  desktop_resource_packages.[N].resource_packages.[N].description.{*}
    string    Product description <Language. The product name in each language>.
  desktop_resource_packages.[N].resource_packages.[N].status
    string    Product status. The options are **normal/onSell**, **sellout**, and **abandon**.
  desktop_resource_packages.[N].resource_packages.[N].period_type
    string    Term type. The value is **MONTH**.
  desktop_resource_packages.[N].resource_packages.[N].period_value
    integer    Quantity, in months.
  desktop_resource_packages.[N].resource_packages.[N].measurement_name
    string    Resource package unit. The value is **hour**.
  desktop_resource_packages.[N].resource_packages.[N].threshold
    integer    Total number of hours available in resource packages.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
