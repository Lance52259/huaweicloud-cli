# ListAvailabilityZones

Queries AZs where Huawei Cloud Workspace is available.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/availability-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zones.[N].availability_zone
    string    AZ code.
  availability_zones.[N].display_name
    string    AZ name.
  availability_zones.[N].i18n.{*}
    string    AZ internationalization information.
  availability_zones.[N].sold_out.products.[N]
    array<string>    IDs of sold-out products.
  availability_zones.[N].product_ids.[N]
    array<string>    Product IDs supported by the current AZ. If this parameter is left empty, all packages are supported.
  availability_zones.[N].visible
    boolean    Visible or not.
  availability_zones.[N].default_availability_zone
    boolean    Whether to set the AZ as a default AZ.
  total_count
    integer    Total number of AZs where Huawei Cloud Workspace is available.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": [
    {
      "availability_zone": "string",
      "default_availability_zone": true,
      "display_name": "string",
      "product_ids": [
        "string"
      ],
      "sold_out": {},
      "visible": true
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
