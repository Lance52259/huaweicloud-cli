# ShowAzDetails

Queries AZs where Huawei Cloud Workspace is available.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/availability-zones/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    required    string    query    AZ ID.
```

## Examples

```bash
hcloud Workspace ShowAzDetails --cli-profile=profileName --project_id=value --availability_zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Corresponds to the **zoneCode** field in the region data of CMDB.
  region_id
    string    Corresponds to the **regionCode** field in the region data of CMDB.
  type
    string    AZ type. Options:
    - **Edge**: edge cloud
    - **Workspace**: Huawei Cloud
  display_name
    string    English name.
  status
    string    Status.
  sold_out.products.[N]
    array<string>    IDs of sold-out products.
  product_ids.[N]
    array<string>    Product ID set.
  mode
    string    Billing mode, which can be dedicated or shared.
  alias
    string    AZ alias, which can contain a maximum of 128 characters, including digits, letters, underscores (_), and hyphens (-).
  public_border_group
    string    Group to which the EIP belongs.
  category
    integer    Category ID:
    - **0**: default
    - **21**: HomeZone
    - **41**: IES
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alias": "string",
  "category": 0,
  "display_name": "string",
  "id": "string",
  "mode": "string",
  "product_ids": [
    "string"
  ],
  "public_border_group": "string",
  "region_id": "string",
  "sold_out": {
    "products": [
      "string"
    ]
  },
  "status": "string",
  "type": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
