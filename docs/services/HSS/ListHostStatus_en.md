# ListHostStatus

This API is used to query ECSs.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --above_version
    optional    boolean    query    **Definition**
    Whether to return all the versions later than the current version.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    The agent statuses are divided into two types:
    - **installed** The **install** statuses include the following:
       - **online**. The agent has been installed and connected to the HSS cloud protection center.
       - **offline**. The agent has been installed, but is disconnected from the HSS cloud protection center.
      - **install_failed**. An error or problem occurred, leading to an installation failure.
      - **installing**. The agent is being installed.
    - **not_installed** The agent has not been installed on a server.
    To filter agents in all the states except **online**, set the filter to **not_online** (used as a query condition only).
    **Default Value**
    N/A
  --agent_upgradable
    optional    boolean    query    **Definition**
    Whether the agent can be upgraded.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **important**: important asset
    - **common**: common asset
    - **test**
    **Default Value**
    N/A
  --binding_key
    optional    boolean    query    **Definition**
    Whether a DEW key is bound.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --charging_mode
    optional    string    query    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: yearly/monthly
    - **on_demand**: pay-per-use
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --detect_result
    optional    string    query    **Definition**
    Check result.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
      - **undetected**: not checked
      - **clean**: no risks detected
      - **risk**: risks detected
      - **scanning**: scan in progress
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
  --get_common_login_locations
    optional    boolean    query    **Definition**
    Whether to obtain the common login locations of a server.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --group_id
    optional    string    query    Unique ID of a server group.
  --group_name
    optional    string    query    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --has_baseline
    optional    boolean    query    **Definition**
    Whether there are baseline risks.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --has_intrusion
    optional    boolean    query    **Definition**
    Whether there are alarms.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --has_vul
    optional    boolean    query    **Definition**
    Whether there are vulnerabilities.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id_list
    optional    string    query    **Definition**
    Server ID list.
    **Constraints**
    N/A
    **Range**
    A server ID contains 1 to 36 characters.
    Number of server IDs to be queried. 1 to 100 IDs are allowed.
    Use commas (,) to separate them.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --host_name_list
    optional    string    query    **Definition**
    Server name list.
    **Constraints**
    N/A
    **Range**
    A server name contains 1 to 64 characters.
    Number of server names to be queried. 1 to 60 names are allowed.
    Use commas (,) to separate them.
    **Default Value**
    N/A
  --host_status
    optional    string    query    **Definition**
    Server status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
    **Default Value**
    N/A
  --incluster
    optional    boolean    query    **Definition**
    Whether a node is in a cluster.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --install_mode
    optional    boolean    query    **Definition**
    Whether the installation mode is enabled.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --ip_addr
    optional    string    query    **Definition**
    EIP or private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --label
    optional    string    query    **Definition**
    Asset tag.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --os_type
    optional    string    query    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **Linux**
    - **Windows**
    **Default Value**
    N/A
  --outside_host
    optional    boolean    query    **Definition**
    Whether a server is a Huawei Cloud server.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --policy_group_id
    optional    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --policy_group_name
    optional    string    query    **Definition**
    Policy group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --private_ip_list
    optional    string    query    **Definition**
    Server private IP address list.
    **Constraints**
    N/A
    **Range**
    A server private IP address contains 1 to 39 characters.
    Number of private IP addresses to be queried in batches. 1 to 100 IP addresses are allowed.
    Use commas (,) to separate them.
    **Default Value**
    N/A
  --protect_degradation
    optional    boolean    query    **Definition**
    Whether the protection is degraded.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --protect_interrupt
    optional    boolean    query    **Definition**
    Whether the protection is interrupted.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --protect_status
    optional    string    query    **Definition**
    Protection status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **closed**
    - **opened**
    - **protection_exception**
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --public_ip_list
    optional    string    query    **Definition**
    Server EIP list.
    **Constraints**
    N/A
    **Range**
    A server EIP contains 1 to 39 characters.
    Number of server EIPs to be queried. 1 to 100 EIPs are allowed.
    Use commas (,) to separate them.
    **Default Value**
    N/A
  --refresh
    optional    boolean    query    **Definition**
    Whether to forcibly synchronize servers from ECS.
    **Constraints**
    N/A
    **Range**
    **true** or **false**
    **Default Value**
    N/A
  --server_group
    optional    string    query    **Definition**
    Server group of an asset.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    **Constraints**
    N/A
    **Range**
    - **asc**: ascending
    - **desc**: descending
    **Default Value**
    N/A
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    **Constraints**
    N/A
    **Range**
    Only **risk_num** is supported.
    **Default Value**
    N/A
  --version
    optional    string    query    **Definition**
    Enabled HSS edition.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    **Default Value**
    N/A
  --vpc_id
    optional    string    query    **Definition**
    VPC ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHostStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "above_version": true,
    "agent_status": "value",
    "agent_upgradable": true,
    "asset_value": "value",
    "binding_key": true,
    "charging_mode": "value",
    "cluster_id": "value",
    "detect_result": "value",
    "enterprise_project_id": "value",
    "get_common_login_locations": true,
    "group_id": "value",
    "group_name": "value",
    "has_baseline": true,
    "has_intrusion": true,
    "has_vul": true,
    "host_id": "value",
    "host_id_list": "value",
    "host_name": "value",
    "host_name_list": "value",
    "host_status": "value",
    "incluster": true,
    "install_mode": true,
    "ip_addr": "value",
    "label": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "outside_host": true,
    "policy_group_id": "value",
    "policy_group_name": "value",
    "private_ip": "value",
    "private_ip_list": "value",
    "protect_degradation": true,
    "protect_interrupt": true,
    "protect_status": "value",
    "public_ip": "value",
    "public_ip_list": "value",
    "refresh": true,
    "server_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "version": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].enterprise_project_name
    string    **Definition**
    Enterprise project name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].os_name
    string    **Definition**
    System name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].os_version
    string    **Definition**
    System version.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].kernel_version
    string    **Definition**
    Kernel version.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    The options are as follows:
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    The options are as follows:
    - **installed**
    - **not_installed**
     - **online**
       - **offline**
      - **install_failed**
      - **installing**
  data_list.[N].install_result_code
    string    **Definition**
    Installation result.
    **Range**
    The options are as follows:
      - **install_succeed**: The installation is successful.
      - **network_access_timeout**: Connection timed out. Network error.
      - **invalid_port**: The port is invalid.
      - **auth_failed**: The authentication failed due to incorrect password.
      - **permission_denied**: Insufficient permissions.
      - **no_available_vpc**: There is no server with an online agent in the current VPC.
    - **install_exception**: The installation is abnormal.
      - **invalid_param**: Incorrect parameter.
      - **install_failed**: Installation failed.
      - **package_unavailable**: The installation package is invalid.
      - **os_type_not_support**: Incorrect OS type.
      - **os_arch_not_support**: Incorrect OS architecture.
  data_list.[N].version
    string    **Definition**
    Enabled HSS edition.
    **Range**
    The options are as follows:
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
  data_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    The options are as follows:
    - **closed**: not protected
    - **opened**: protected
    - **protection_exception**
  data_list.[N].os_image
    string    **Definition**
    System image.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].os_type
    string    **Definition**
    OS type.
    **Range**
    The options are as follows:
      - Linux
      - **Windows**
  data_list.[N].os_bit
    string    **Definition**
    OS bit version.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].detect_result
    string    **Definition**
    Cloud server security scan result.
    **Range**
    The options are as follows:
    - **undetected**: not checked
    - **clean**: no risks detected
    - **risk**: risks detected
    - **scanning**: scan in progress
  data_list.[N].expire_time
    integer    **Definition**
    Trial edition expiration time.
    **Range**
    -1 to 4,824,695,185,000. (**-1** indicates the quota of the non-trial edition. If the value is not **-1**, it indicates the expiration time of the trial edition.)
  data_list.[N].charging_mode
    string    **Definition**
    Billing mode.
    **Range**
    The options are as follows:
      - **packet_cycle**: yearly/monthly
      - **on_demand**: pay-per-use
  data_list.[N].resource_id
    string    **Definition**
    HSS quota ID (UUID).
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].outside_host
    boolean    **Definition**
    Whether a server is a non-Huawei Cloud server.
    **Range**
    **true** or **false**
  data_list.[N].group_id
    string    **Definition**
    Server group ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].policy_group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].policy_group_name
    string    **Definition**
    Policy group name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].asset
    integer    **Definition**
    Asset risk.
    **Range**
    0-2097152
  data_list.[N].vulnerability
    integer    **Definition**
    Total number of vulnerabilities, including Linux, Windows, Web-CMS, and application vulnerabilities.
    **Range**
    0-2097152
  data_list.[N].baseline
    integer    **Definition**
    Total number of baseline risks, including configuration risks and weak passwords.
    **Range**
    0-2097152
  data_list.[N].intrusion
    integer    **Definition**
    Total intrusion risks.
    **Range**
    0-2097152
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    The options are as follows:
      - **important**
      - **common**
      - **test**
  data_list.[N].labels.[N]
    array<string>    **Definition**
    Tag list.
    **Range**
    N/A
  data_list.[N].agent_create_time
    integer    **Definition**
    Agent installation time, which is a timestamp. The default unit is milliseconds.
    **Range**
    0-4824695185000
  data_list.[N].agent_update_time
    integer    **Definition**
    Time when the agent status is changed. This is a timestamp. The default unit is milliseconds.
    **Range**
    0-4824695185000
  data_list.[N].agent_version
    string    **Definition**
    Agent version.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].upgrade_status
    string    **Definition**
    Upgrade status.
    **Range**
    The options are as follows:
      - **not_upgrade**: Not upgraded. This is the default status. The customer has not delivered any upgrade command to the server.
      - **upgrading**: The upgrade is in progress.
      - **upgrade_failed**: The upgrade failed.
      - **upgrade_succeed**: The upgrade is successful.
  data_list.[N].upgrade_result_code
    string    **Definition**
    Upgrade failure cause. This parameter is displayed only when **upgrade_status** is **upgrade_failed**.
    **Range**
    The options are as follows:
    - **package_unavailable**: The upgrade package fails to be parsed because the upgrade file is incorrect.
    - **network_access_timeout**: Failed to download the upgrade package because the network is abnormal.
    - **agent_offline**: The agent is offline.
    - **hostguard_abnormal**: The agent process is abnormal.
    - **insufficient_disk_space**: The disk space is insufficient.
    - **failed_to_replace_file**: Failed to replace the file.
  data_list.[N].upgradable
    boolean    **Definition**
    Whether the agent of the server can be upgraded
    **Range**
    **true** or **false**
  data_list.[N].open_time
    integer    **Definition**
    Time when the protection is enabled. This is a timestamp. The default unit is milliseconds.
    **Range**
    0-4824695185000
  data_list.[N].protect_interrupt
    boolean    **Definition**
    Whether protection is interrupted.
    **Range**
    **true** or **false**
  data_list.[N].protect_degradation
    boolean    **Definition**
    Whether protection is degraded.
    **Range**
    **true** or **false**
  data_list.[N].host_sources
    string    **Definition**
    Server source.
    **Range**
    The options are as follows:
      - **ecs**: Huawei Cloud ECS.
    - **outside**: non-Huawei Cloud servers.
      - **workspace**: Huawei Cloud Workspace.
  data_list.[N].interrupt_reason
    string    **Definition**
    Cause of protection interruption.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].degradation_reason
    string    **Definition**
    Protection degradation cause.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].key_name
    string    **Definition**
    Name of the used key pair.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].auto_open_version
    string    **Definition**
    CCE server.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].install_progress
    integer    **Definition**
    Installation progress.
    **Range**
    0-100
  data_list.[N].vpc_id
    string    **Definition**
    vpc id
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].common_login_area_codes.[N]
    array<integer>    **Definition**
    Common server login location ID used for backend identification.
    **Range**
    N/A
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].container_type
    integer    Whether a container environment exists.
    - **0**: no
    - **1**: yes
  data_list.[N].ransom_protection_status
    string    **Definition**
    Ransomware prevention status
    **Range**
      - **closed**: protection disabled
      - **opened**: protected
      - **opening**: being enabled
      - **closing**: being disabled
      - **protect_failed**: protection failed
      - **protect_degraded**: protection degraded
  data_list.[N].wtp_protect_status
    string    **Definition**
    WTP status.
    **Range**
    - **closed**: disabled
      - **opened**: protected
      - **opening**: being enabled
      - **closing**: being disabled
      - **open_failed**: protection failed
      - **partial_protection**: partially protected
    - **protection_pause**: protection paused
  data_list.[N].two_factor_auth
    boolean    **Definition**
    Whether to enable two-factor authentication (2FA).
    **Range**
    - **true**: yes
    - **false**: no
  data_list.[N].data_center_tag
    string    **Definition**
    Data center ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].service_provider_name
    string    **Definition**
    Service provider name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].node_runtime_info.[N].runtime_type
    string    **Definition**
    Runtime type.
    **Range**
    - **docker**: Docker runtime
    - **containerd**: containerd runtime
    - **podman**: podman runtime
    - **isulad**: iSulad runtime
    - **crio**: crio runtime
    - **unknown**: unknown runtime
  data_list.[N].node_runtime_info.[N].runtime_version
    string    **Definition**
    Runtime Version
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].node_runtime_info.[N].storage_driver.[N]
    array<string>    **Definition**
    Runtime storage driver type.
    **Range**
    - overlay
    - overlay2
    - aufs
    - devicemapper
  data_list.[N].mode
    string    **Definition**
    Resource limit type: **default**,** customized**, or **adaptive**
    **Range**
    The value ranges from 0 to 32.
  data_list.[N].cpu_limit
    string    **Definition**
    Maximum number of CPUs
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].mem_limit
    string    **Definition**
    Maximum memory size
    **Range**
    The value can contain 0 to 32 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_create_time": 0,
      "agent_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "agent_status": "online",
      "agent_update_time": 0,
      "asset": 0,
      "asset_value": "common",
      "baseline": 0,
      "charging_mode": "packet_cycle",
      "detect_result": "risk",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": -1,
      "group_id": "7c659ea3-006f-4687-9f1c-6d975d955f37",
      "group_name": "default",
      "host_id": "caa958ad-a481-4d46-b51e-6861b8864515",
      "host_name": "ecs-r00431580-ubuntu",
      "host_status": "ACTIVE",
      "intrusion": 0,
      "labels": [
        ""
      ],
      "open_time": 0,
      "os_bit": "64",
      "os_type": "Linux",
      "outside_host": false,
      "policy_group_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "policy_group_name": "wtp_ecs-r00431580-ubuntu(default)",
      "private_ip": "192.168.0.182",
      "protect_interrupt": false,
      "protect_status": "opened",
      "public_ip": "100.85.123.9",
      "resource_id": "60f08ea4-c74e-4a45-be1c-3c057e373af2",
      "version": "hss.version.wtp",
      "vulnerability": 97
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
