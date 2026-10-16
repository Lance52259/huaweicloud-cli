# ListAvailableZones

This API is used to query the AZ ID for creating an instance.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/available-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RocketMQ ListAvailableZones --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    **Definition**
    Region ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].soldOut
    boolean    **Definition**
    Whether resources are sold out.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  available_zones.[N].id
    string    **Definition**
    AZ ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].code
    string    **Definition**
    AZ code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].name
    string    **Definition**
    AZ name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].port
    string    **Definition**
    AZ port.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].resource_availability
    string    **Definition**
    Whether the AZ has available resources.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].default_az
    boolean    **Definition**
    Whether the AZ is the default one.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  available_zones.[N].remain_time
    integer    **Definition**
    Remaining time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  available_zones.[N].ipv6_enable
    boolean    **Definition**
    Whether IPv6 is supported. [Huawei Cloud Stack does not support this parameter.](tag:hcs,hcs_oemout)
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  available_zones.[N].mode
    string    **Definition**
    AZ mode.
    **Range**
    - **dedicated**: edge AZ
    - **shared**: local AZ
    - **center**: central AZ
  available_zones.[N].scope
    string    **Definition**
    AZ group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zones": [
    {
      "code": "string",
      "default_az": true,
      "id": "string",
      "ipv6_enable": true,
      "mode": "string",
      "name": "string",
      "port": "string",
      "remain_time": 0,
      "resource_availability": "string",
      "scope": "string",
      "soldOut": true
    }
  ],
  "region_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
