# UpgradeAgents

This API is used to upgrade the agent.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/host-management/upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --operate_all
    required    boolean    body    **Definition**
    Whether to perform a full upgrade.
    **Constraints**
    N/A
    **Range**
    - **true**: Perform a full upgrade. You do not need to specify **host_id_list**. The servers that meet the upgrade requirements will be filtered based on other filter criteria.
    - **false**: Upgrade specified servers. You need to specify **host_id_list**. Only the specified servers will be upgraded.
    **Default Value**
    false
  --asset_value
    optional    string    body    Asset importance.
    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    
    **Default Value**
    N/A
  --group_id
    optional    string    body    **Definition**
    Unique ID of the server group that the server belongs to.
    **Range**
    The value can contain 0 to 64 characters.
  --host_id
    optional    string    body    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID list.
    **Range**
    N/A
  --host_name
    optional    string    body    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  --os_type
    optional    string    body    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    - **Linux**
    - **Windows**
    
    **Default Value**
    N/A
  --policy_group_id
    optional    string    body    **Definition**
    Policy group ID.
    **Range**
    Length: 36 to 64 characters
  --private_ip
    optional    string    body    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  --protect_status
    optional    string    body    **Definition**
    Protection status.
    **Constraints**
    N/A
    **Range**
    - **closed**: not protected
    - **opened**: protected
    **Default Value**
    N/A
  --public_ip
    optional    string    body    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  --version
    optional    string    body    **Definition**
    Edition
    **Constraints**
    N/A
    **Range**
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS UpgradeAgents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpgradeAgents --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asset_value": "value",
    "group_id": "value",
    "host_id": "value",
    "host_id_list": [
      {}
    ],
    "host_name": "value",
    "operate_all": true,
    "os_type": "value",
    "policy_group_id": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpgradeAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
