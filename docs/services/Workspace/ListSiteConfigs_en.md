# ListSiteConfigs

Queries site information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/sites`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    optional    string    query    AZ.
  --site_type
    optional    string    query    Site type. The value can be **CENTER** or **IES**.
```

## Examples

```bash
hcloud Workspace ListSiteConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  site_infos.[N].site_id
    string    Site ID.
  site_infos.[N].site_name
    string    Site name.
  site_infos.[N].site_type
    string    Configuration status.
    - **CENTER**: center initialization
    - **IES**: edge initialization
  site_infos.[N].project_id
    string    Project ID.
  site_infos.[N].status
    string    Site status.
  site_infos.[N].create_time
    string    Creation time.
  site_infos.[N].network_config.vpc_id
    string    VPC ID.
  site_infos.[N].network_config.vpc_name
    string    VPC name.
  site_infos.[N].network_config.subnet_ids.[N]
    array<string>    Service subnet. You can specify the returned network ID to subscribe to a desktop.
  site_infos.[N].network_config.management_subnet_cidr
    string    The subnet segment occupied by the backend management component.
  site_infos.[N].network_config.management_node_subnet_id
    string    The subnet ID occupied by the managed node among the business subnets returned by subnet_ids.
  site_infos.[N].network_config.vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    Information about used subnets.
  site_infos.[N].network_config.vpc_config_infos.[N].vpc_id
    string    VPC ID.
  site_infos.[N].network_config.vpc_config_infos.[N].subnet_ids.[N]
    array<string>    Subnet IDs
  site_infos.[N].network_config.vpc_config_infos.[N].default_access_vpc
    boolean    Whether the default access VPC is used.
  site_infos.[N].network_config.dc_vnc_ip
    string    User-defined Direct Connect VNC address.
  total_count
    integer    Total number of sites.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "site_infos": [
    {
      "project_id": "902b906e372241fe9b4e2e7280d64613",
      "site_id": "22033f05-b7e1-44c4-a45f-630aa8acc42c",
      "site_name": "Huawei Cloud Central Site",
      "site_type": "CENTER",
      "status": "openSuccess"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
