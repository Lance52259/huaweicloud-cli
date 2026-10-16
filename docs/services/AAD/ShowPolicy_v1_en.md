# ShowPolicy

Querying Policy Details

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/policies/{{policy_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    policy id
```

## Examples

```bash
hcloud AAD ShowPolicy/v1 --cli-profile=profileName --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    policy id
  package_id
    string    package id
  name
    string    policy name
  clean_threshold
    integer    clean threshold
  pop_policy.block_location.[N]
    array<string>    the list of block location
  pop_policy.block_protocol.[N]
    array<string>    the list of block protocol
  pop_policy.bw_list.black_ip_list.[N]
    array<string>    the list of black ips
  pop_policy.bw_list.white_ip_list.[N]
    array<string>    the list of white ips
  pop_policy.connection_protection
    boolean    whether to enable connection protection
  pop_policy.connection_protection_list.[N]
    array<string>    the list of connection protection
  pop_policy.fingerprint_count
    integer    the count of fingerprints
  pop_policy.port_block_count
    integer    the count of blocked ports
  pop_policy.watermark_count
    integer    the count of watermarks
  pop_policy.if_exist_traffic
    boolean    whether traffic exists
  pop_policy.pop
    string    fixed value:ALL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clean_threshold": 120,
  "id": "798d8975-f7cf-490f-b990-747ebaf41248",
  "name": "sadf",
  "package_id": "09b5ae8e-ae05-49ff-80fc-8bdf68c16499",
  "pop_policy": {
    "block_location": [],
    "block_protocol": [],
    "bw_list": {
      "black_ip_list": [],
      "white_ip_list": []
    },
    "connection_protection": false,
    "connection_protection_list": [],
    "fingerprint_count": 0,
    "if_exist_traffic": false,
    "pop": "ALL",
    "port_block_count": 0,
    "watermark_count": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
