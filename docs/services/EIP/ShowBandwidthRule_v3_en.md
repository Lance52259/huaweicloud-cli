# ShowBandwidthRule

This API is used to query grouping rules of a specified bandwidth.

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules/{{bandwidth_rules_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth.
  --bandwidth_rules_id
    required    string    path    Bandwidth rule ID, which uniquely identifies the bandwidth rule.
  --fields
    optional    string    query    - Definition: Field. Format: \"fields=id&fields=name&...\"
    - Supported fields: **id**, **name**, **egress_size**, **egress_guarented_size**, **ingress_size**, **ingress_guarented_size**, and **admin_state_up**
```

## Examples

```bash
hcloud EIP ShowBandwidthRule/v3 --cli-profile=profileName --project_id=value --bandwidth_id=value --bandwidth_rules_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_rule.id
    string    - Definition: Bandwidth rule ID.
  bandwidth_rule.name
    string    - Definition: Bandwidth rule name.
  bandwidth_rule.admin_state_up
    boolean    - Definition: Configuration status. The value **False** indicates that the configuration does not take effect.
  bandwidth_rule.egress_size
    integer    - Definition: Maximum outbound bandwidth in Mbit/s.
    - The value range ranges from **0** to *n*, where *n* indicates the bandwidth size. If the value is set to **0**, the maximum bandwidth size will be used.
  bandwidth_rule.egress_guarented_size
    integer    - Definition: Guaranteed outbound bandwidth in Mbit/s. The value ranges from **0** to *x*, where *x* indicates the remaining bandwidth.
  bandwidth_rule.publicip_info.[N].publicip_id
    string    EIP ID.
  bandwidth_rule.publicip_info.[N].publicip_address
    string    EIP. If IPv6 is used, the value is the IPv4 EIP corresponding to the IPv6 address.
  bandwidth_rule.publicip_info.[N].publicipv6_address
    string    This field is unavailable if IPv4 is used.
  bandwidth_rule.publicip_info.[N].publicip_type
    string    Network where the EIP is located.
  bandwidth_rule.publicip_info.[N].ip_version
    integer    IP address version.
  bandwidth_rule.bandwidthId
    string    - Definition: Bandwidth ID.
  bandwidth_rule.description
    string    - Definition: Description.
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_rule": {
    "admin_state_up": true,
    "bandwidth_id": "065162a2-8166-4d0d-ab1e-4b8d192c330c",
    "description": null,
    "egress_guarented_size": 0,
    "egress_size": 0,
    "id": "063c367d-8480-4e5e-a80e-56adaccc030b",
    "name": "v3eip",
    "publicip_info": {
      "ip_version": 4,
      "publicip_address": "161.xx.xx.9",
      "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
      "publicip_type": "5_bgp"
    }
  },
  "request_id": "dd5d37aa-b3c3-4e8a-934f-c8f73c83eb56"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
