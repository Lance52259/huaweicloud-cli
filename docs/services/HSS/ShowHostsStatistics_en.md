# ShowHostsStatistics

This API is used to collect server statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/host-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowHostsStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of servers.
  risk_num
    integer    Unsafe servers
  unprotected_num
    integer    Number of unprotected servers
  not_installed_num
    integer    Number of agents that are not installed
  installed_failed_num
    integer    Failed agent installations
  not_online_num
    integer    Number of offline agents
  version_basic_num
    integer    Number of servers of the basic edition
  version_advanced_num
    integer    Number of servers of the professional edition
  version_enterprise_num
    integer    Number of servers of the enterprise edition
  version_premium_num
    integer    Number of servers of the premium edition
  version_wtp_num
    integer    Number of servers of the WTP edition
  version_container_num
    integer    Number of servers of the container edition
  host_group_num
    integer    Total number of server groups
  server_group_num
    integer    Number of asset server groups
  asset_value_list.[N].value_type
    string    Importance Type
  asset_value_list.[N].host_num
    integer    Number of servers
  server_group_list.[N].server_group_id
    string    Server group ID
  server_group_list.[N].server_group_name
    string    Server group name
  server_group_list.[N].host_num
    integer    Number of hosts allocated to the server group.
  ignore_host_num
    integer    Ignored servers
  protected_num
    integer    Protected servers
  protect_interrupt_num
    integer    Number of servers with protection interruption
  idle_num
    integer    Idle quota
  premium_non_sp_num
    integer    Number of hosts with agent self-protection disabled of the premium edition
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_value_list": [
    {
      "host_num": 1,
      "value_type": "important"
    }
  ],
  "host_group_num": 1,
  "idle_num": 1,
  "ignore_host_num": 1,
  "installed_failed_num": 1,
  "not_installed_num": 1,
  "not_online_num": 1,
  "premium_non_sp_num": 1,
  "protect_interrupt_num": 1,
  "protected_num": 1,
  "risk_num": 2,
  "server_group_list": [
    {
      "host_num": 1,
      "server_group_id": "xxx",
      "server_group_name": "xxx"
    }
  ],
  "server_group_num": 1,
  "total_num": 1,
  "unprotected_num": 1,
  "version_advanced_num": 1,
  "version_basic_num": 1,
  "version_container_num": 1,
  "version_enterprise_num": 1,
  "version_premium_num": 1,
  "version_wtp_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
