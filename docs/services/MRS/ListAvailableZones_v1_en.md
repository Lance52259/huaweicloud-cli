# ListAvailableZones

This API is used to query the ID of the AZ, which you will need to create a cluster.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{region_id}}/available-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region_id
    required    string    path    Region ID
  --scope
    optional    string    query    AZ range
```

## Examples

```bash
hcloud MRS ListAvailableZones/v1 --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  available_zones.[N].id
    string    AZ code
  available_zones.[N].az_code
    string    AZ code
  available_zones.[N].az_name
    string    AZ name
  available_zones.[N].az_id
    string    AZ ID
  available_zones.[N].status
    string    AZ status
  available_zones.[N].region_id
    string    Region ID
  available_zones.[N].az_group_id
    string    AZ group ID
  available_zones.[N].az_type
    string    AZ type. Available values are as follows:
    Core
    Satellite
    Dedicated
    Virtual
    Edge
    Central edge
    Hybrid cloud
  available_zones.[N].az_tags.mode
    string    AZ mode. The value can be **dedicate** or **shared**.
  available_zones.[N].az_tags.alias
    string    AZ alias
  available_zones.[N].az_tags.public_border_group
    string    Group to which the AZ belongs. The default value is **center**.
  available_zones.[N].az_category
    integer    The type of the current availability zone. Available values are as follows:
    - 0: Main availability zone of the public cloud
    - 21: Home availability zone
    - 41: Edge availability zone
  available_zones.[N].charge_policy
    string    The sales policy of the current availability zone. Available values are as follows:
    - charge: Billing
    - notCharge: Non-billing
  default_az_code
    string    Default AZ code
  support_physical_az_group
    boolean    Supported physical AZ groups
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zones": [
    {
      "az_code": "cn-north-7a",
      "az_group_id": "",
      "az_id": "8c90c2a4e2594c0782faa6b205afeca7",
      "az_name": "AZ 1",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7a",
      "region_id": "cn-north-7",
      "status": "Running"
    },
    {
      "az_code": "cn-north-7b",
      "az_id": "d539378ec1314c85b76fefa3f7071458",
      "az_name": "AZ 2",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7b",
      "region_id": "cn-north-7",
      "status": "Running"
    },
    {
      "az_code": "cn-north-7c",
      "az_id": "9f1c5806706d4c1fb0eb72f0a9b18c77",
      "az_name": "AZ 3",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7c",
      "region_id": "cn-north-7",
      "status": "Running"
    }
  ],
  "default_az_code": "cn-north-7a",
  "support_physical_az_group": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
