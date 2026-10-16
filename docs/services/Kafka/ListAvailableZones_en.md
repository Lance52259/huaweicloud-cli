# ListAvailableZones

This API is used to query the AZ ID for creating an instance.

- Service: Kafka (Kafka)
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
hcloud Kafka ListAvailableZones --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    **Definition**:
    Region ID.
    **Range**:
    N/A
  available_zones.[N].soldOut
    boolean    **Definition**:
    Indicates whether resources are sold out.
    **Range**:
    - **true**: Yes
    - **false**: No
  available_zones.[N].id
    string    **Definition**:
    AZ ID.
    **Range**:
    N/A
  available_zones.[N].code
    string    **Definition**:
    AZ code.
    **Range**:
    N/A
  available_zones.[N].name
    string    **Definition**:
    AZ name.
    **Range**:
    N/A
  available_zones.[N].port
    string    **Definition**:
    AZ port.
    **Range**:
    N/A
  available_zones.[N].resource_availability
    string    **Definition**:
    Indicates whether the AZ has available resources.
    **Range**:
    - **true**: Yes
    - **false**: No
  available_zones.[N].default_az
    boolean    **Definition**:
    Whether the AZ is the default AZ.
    **Range**:
    - **true**: Yes
    - **false**: No
  available_zones.[N].remain_time
    integer    **Definition**:
    Remaining time, which is a Unix timestamp.
    **Range**:
    N/A
  available_zones.[N].ipv6_enable
    boolean    **Definition**
    Whether IPv6 is supported. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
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
      "name": "string",
      "port": "string",
      "remain_time": 0,
      "resource_availability": "string",
      "soldOut": true
    }
  ],
  "region_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
