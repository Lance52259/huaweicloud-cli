# CreateBandwidthRule

This API is used to create a bandwidth grouping rule.

- Service: EIP (EIP)
- API Version: v3
- Request: `POST /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth.
  --bandwidth_rule.[N].egress_guarented_size
    required    integer    body    - Definition: Guaranteed outbound bandwidth size.
  --bandwidth_rule.[N].egress_size
    required    integer    body    - Definition: Outbound bandwidth size.
  --bandwidth_rule.[N].admin_state_up
    optional    boolean    body    - Definition: Whether the bandwidth grouping rule is enabled or not. The filter is **admin_state_up**.
  --bandwidth_rule.[N].description
    optional    string    body    - Definition: Bandwidth rule description.
    - Range: The value can contain 1 to 255 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --bandwidth_rule.[N].name
    optional    string    body    - Definition: Bandwidth rule name.
    - Range: The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --bandwidth_rule.[N].publicip_info.[N].publicip_id
    optional    string    body    - 功能说明：带宽对应的弹性公网IP或IPv6端口PORT的唯一标识
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP CreateBandwidthRule/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP CreateBandwidthRule/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_rule": [
      {
        "admin_state_up": true,
        "description": "string",
        "egress_guarented_size": 0,
        "egress_size": 0,
        "name": "string",
        "publicip_info": [
          {
            "publicip_id": "string"
          }
        ]
      }
    ]
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP CreateBandwidthRule/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "bandwidth_rules": {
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
  "request_id": "6db4ae38-62d0-4dbd-8973-1bbe6014302b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
