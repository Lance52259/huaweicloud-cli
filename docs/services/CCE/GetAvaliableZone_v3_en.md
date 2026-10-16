# GetAvaliableZone

This API is used to obtain the AZ list.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v2/availabilityZones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --locale
    optional    string    query    **Definition**: 
    AZ name display setting by region 
    **Range**: 
    - **zh-cn**: displays the Chinese name. 
    - **en-us**: displays the English name, for example, **AZ1**.
```

## Examples

```bash
hcloud CCE GetAvaliableZone/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**: 
    AZ ID. 
    **Options**:
    N/A
  [N].name
    string    **Definition**: 
    AZ name. 
    **Options**: 
    N/A
  [N].displayName
    string    **Definition**: 
    AZ name displayed in the region where the AZ is located. 
    **Options**: 
    N/A
  [N].azGroupIds.[N]
    array<string>    **Definition**: 
    Groups that an AZ belongs to. An AZ can belong to multiple AZ groups. 
    **Options**: 
    N/A
  [N].publicBorderGroup
    string    **Definition**: 
    Group that an EIP belongs to. In the CloudPond edge scenario, the value is the AZ ID. In the central region, the value is **center**. 
    **Options**: 
    N/A
  [N].category
    string    **Definition**: 
    AZ type. 
    **Options**: 
    - **Default**: central AZ 
    - **IES**: dedicated cloud AZ 
    - **HomeZone**: Intelligent EdgeCloud AZ
  [N].alias
    string    **Definition**: 
    AZ alias. 
    **Options**: 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "alias": "AZ1",
    "azGroupIds": [
      "cn-north-4-all"
    ],
    "category": "Default",
    "displayName": "AZ1",
    "id": "cn-north-4a",
    "name": "AZ1",
    "publicBorderGroup": "center"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
