# ShowInstanceEip

This API is used to query an EIP.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/eip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDB ShowInstanceEip --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  can_enable_public_access
    boolean    Whether public access can be enabled.
  id
    string    EIP ID.
  type
    string    Network type of the EIP.
  port_id
    string    Port ID.
  public_ip_address
    string    EIP.
  private_ip_address
    string    Private IP address.
  status
    string    EIP.
  tenant_id
    string    Tenant ID.
  create_time
    string    Creation time.
  bandwidth_id
    string    Bandwidth ID.
  bandwidth_name
    string    Bandwidth name.
  bandwidth_size
    integer    Bandwidth size.
  bandwidth_share_type
    string    Bandwidth type. The value can be **PER** or **WHOLE**.
  profile
    object    Additional parameters, including the order ID and product ID. If **profile** is specified, the EIP is billed on a yearly/monthly basis.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_id": "2a4b2bc5-2a0a-42df-8f13-2fbe3d8bbbb2",
  "bandwidth_name": "bandwidth-d3f4",
  "bandwidth_share_type": "PER",
  "bandwidth_size": 1,
  "can_enable_public_access": true,
  "create_time": "2024-04-09 13:42:11",
  "id": "45a0ed37-cfa7-4403-8aeb-d720b4e831cf",
  "port_id": "2c02dc5b-a136-4921-b7ad-27e084548616",
  "private_ip_address": "172.16.1.137",
  "profile": {},
  "public_ip_address": "10.83.35.151",
  "status": "ACTIVE",
  "tenant_id": "23a50154cf494ec9ad6883979a12db0a",
  "type": "5_bgp"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
