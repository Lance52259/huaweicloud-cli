# ListNatMappingConfigs

Queries NAT mapping configuration items of a tenant.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/nat-mapping-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_id
    optional    string    query    Site ID. If this parameter is not transferred, the NAT mapping configuration of the first site is returned by default.
```

## Examples

```bash
hcloud Workspace ListNatMappingConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  site_id
    string    Site ID.
  nat_on
    boolean    Whether to enable NAT mapping.
  vag_ips.[N]
    array<string>    vAG IP addresses.
  nat_vag_maps.[N].nat_map_type
    string    NAT mapping type.
    - **PORT**: port mapping
    - **HOST**: address mapping
  nat_vag_maps.[N].nat_map_value
    string    If **nat_map_type** is set to **PORT**, the value is 9443 or 9445.
    If **nat_map_type** is set to **HOST**, the value is the access address.
  nat_vag_maps.[N].nat_ip
    string    NAT IP address.
  nat_vag_maps.[N].nat_port
    string    NAT port.
  nat_vag_maps.[N].vag_ip
    string    vAG IP address.
  nat_vag_maps.[N].vag_port
    string    vAG port.
  nat_vag_maps.[N].access_filter_type
    integer    Whether the management of tags and enterprise projects is supported. **0**: disabled; **1**: enabled
  nat_vag_maps.[N].enterprise_project_id
    string    Enterprise project ID.
  nat_vag_maps.[N].assist_auth_enabled
    boolean    Whether to enable auxiliary authentication for address mapping.
  nat_vag_maps.[N].tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  nat_vag_maps.[N].tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "site_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
