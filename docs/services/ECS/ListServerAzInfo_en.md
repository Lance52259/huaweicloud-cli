# ListServerAzInfo

Querying the AZ List

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/availability-zones`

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
hcloud ECS ListServerAzInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zones.[N].availability_zone_id
    string    AZ ID
  availability_zones.[N].type
    string    AZ Type
  availability_zones.[N].mode
    string    AZ mode
  availability_zones.[N].public_border_group
    string    Public network border group, which identifies the network EIP type and is used to search for available EIP pools in an AZ.
  availability_zones.[N].alias
    string    Available Distinguished Names
  availability_zones.[N].az_group_ids.[N]
    array<string>    Specifies the list of AZ groups to which the AZ belongs.
  availability_zones.[N].category
    integer    Specifies the subtype of the AZ type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zone": {
    "alias": "IES_test",
    "availability_zone_id": "br-iaas-testla",
    "az_group_ids": [
      "br-iaas-testla"
    ],
    "category": 21,
    "mode": "dedicated",
    "public_border_group": "br-iaas-testla",
    "type": "Edge"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
