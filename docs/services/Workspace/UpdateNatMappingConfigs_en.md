# UpdateNatMappingConfigs

Modifies NAT mapping configuration items of a tenant.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/nat-mapping-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateNatMappingConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateNatMappingConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nat_on": true,
    "nat_vag_maps": [
      {
        "access_filter_type": 0,
        "assist_auth_enabled": true,
        "enterprise_project_id": "string",
        "nat_ip": "string",
        "nat_map_type": "PORT",
        "nat_map_value": "string",
        "nat_port": "string",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "vag_ip": "string"
      }
    ],
    "site_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateNatMappingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
