# UpdateNatMappingConfigs

Modifies NAT mapping configuration items of a tenant.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/nat-mapping-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_on
    optional    boolean    body    Whether to enable NAT mapping.
  --nat_vag_maps.[N].access_filter_type
    optional    integer    body    Whether the management of tags and enterprise projects is supported. **0**: disabled; **1**: enabled
  --nat_vag_maps.[N].assist_auth_enabled
    optional    boolean    body    Whether to enable auxiliary authentication for address mapping.
  --nat_vag_maps.[N].enterprise_project_id
    optional    string    body    Enterprise project ID.
  --nat_vag_maps.[N].nat_ip
    optional    string    body    NAT IP address.
  --nat_vag_maps.[N].nat_map_type
    optional    string    body    NAT mapping type.
    - **PORT**: port mapping
    - **HOST**: address mapping, allowing for a maximum of 10 addresses
  --nat_vag_maps.[N].nat_map_value
    optional    string    body    If **nat_map_type** is set to **PORT**, the value is 9443 or 9445.
    If **nat_map_type** is set to **HOST**, the value is the access address.
  --nat_vag_maps.[N].nat_port
    optional    string    body    NAT port. The value ranges from 0 to 65535.
  --nat_vag_maps.[N].tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --nat_vag_maps.[N].tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --nat_vag_maps.[N].vag_ip
    optional    string    body    vAG IP address.
  --site_id
    optional    string    body    Site ID.
```

## Examples

1. Run `hcloud Workspace UpdateNatMappingConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateNatMappingConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "nat_on": true,
    "nat_vag_maps": [
      {
        "access_filter_type": 1,
        "assist_auth_enabled": true,
        "enterprise_project_id": "value",
        "nat_ip": "value",
        "nat_map_type": "value",
        "nat_map_value": "value",
        "nat_port": "value",
        "tags": [
          {
            "key": "value",
            "value": "value"
          }
        ],
        "vag_ip": "value"
      }
    ],
    "site_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateNatMappingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
