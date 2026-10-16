# ListAvailabilityZone

Queries AZs where Huawei Cloud Workspace is available.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/availability-zone`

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
hcloud WorkspaceApp ListAvailabilityZone --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zones.[N].availability_zone
    string    AZ code
  availability_zones.[N].display_name
    string    AZ name
  availability_zones.[N].i18n.{*}.zh_cn
    string    AZ name in Chinese.
  availability_zones.[N].i18n.{*}.en_us
    string    AZ name in English.
  availability_zones.[N].sold_out.products.[N]
    array<string>    IDs of sold-out products.
  availability_zones.[N].product_ids.[N]
    array<string>    Product IDs supported by the current AZ. If this parameter is not specified, all packages are supported.
  availability_zones.[N].visible
    boolean    Whether it is visible.
  availability_zones.[N].default_availability_zone
    boolean    Whether to set an AZ as the default AZ.
  total_count
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": [
    {
      "availability_zone": "cn-north-7a",
      "default_availability_zone": false,
      "display_name": "cn-north-7a",
      "i18n": {
        "en_us": "AZ1",
        "zh_cn": "AZ1"
      },
      "product_ids": [],
      "sold_out": {
        "products": []
      },
      "visible": true
    },
    {
      "availability_zone": "cn-north-7b",
      "default_availability_zone": false,
      "display_name": "cn-north-7b",
      "i18n": {
        "en_us": "AZ2",
        "zh_cn": "AZ2"
      },
      "product_ids": [],
      "sold_out": {
        "products": []
      },
      "visible": true
    },
    {
      "availability_zone": "cn-north-7c",
      "default_availability_zone": false,
      "display_name": "cn-north-7c",
      "i18n": {
        "en_us": "AZ3",
        "zh_cn": "AZ3"
      },
      "product_ids": [],
      "sold_out": {
        "products": []
      },
      "visible": true
    }
  ],
  "total_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
