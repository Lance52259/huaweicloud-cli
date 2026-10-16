# ListHtapInstanceInfo

This API is used to query HTAP instances.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/htap`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    TaurusDB instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ListHtapInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of HTAP instances.
  instances.[N].id
    string    HTAP instance ID, which is compliant with the UUID format.
  instances.[N].name
    string    HTAP instance name.
  instances.[N].engine_name
    string    HTAP DB engine name.
  instances.[N].engine_version
    string    HTAP DB engine version.
  instances.[N].project_id
    string    Project ID of a tenant in a region.
  instances.[N].instance_state.instance_status
    string    HTAP instance status.
  instances.[N].instance_state.create_fail_error_code
    string    Error code for HTAP instance creation failures.
  instances.[N].instance_state.fail_message
    string    Error message for HTAP instance creation failures.
  instances.[N].instance_state.wait_restart_for_params
    boolean    Whether a reboot is required for parameter updates.
  instances.[N].create_at
    integer    Time when the HTAP instance was created.
  instances.[N].is_frozen
    boolean    Whether the HTAP instance is frozen.
  instances.[N].ha_mode
    string    HTAP instance deployment mode.
  instances.[N].pay_model
    string    Billing mode. Only pay-per-use billing is supported.
    **0**: pay-per-use
    **1**: yearly/monthly
  instances.[N].order_id
    string    Order ID for the yearly/monthly subscription.
  instances.[N].alter_order_id
    string    Alternative order ID for the yearly/monthly subscription.
  instances.[N].data_vip
    string    Private IP address.
  instances.[N].readable_node_infos.[N].data_ip
    string    IP address of the readable node.
  instances.[N].readable_node_infos.[N].node_id
    string    ID of the readable node.
  instances.[N].readable_node_infos.[N].node_name
    string    Name of the readable node.
  instances.[N].proxy_ips.[N]
    array<string>    Proxy IP addresses.
  instances.[N].data_vip_v6
    string    Private IPv6 address.
  instances.[N].port
    integer    Database port.
  instances.[N].available_zones.[N].code
    string    AZ code.
  instances.[N].available_zones.[N].description
    string    AZ description.
  instances.[N].available_zones.[N].az_type
    string    AZ type.
  instances.[N].current_actions.[N].id
    string    Instance or node action ID.
  instances.[N].current_actions.[N].action
    string    Instance or node action name.
  instances.[N].current_actions.[N].object_id
    string    Object ID of the instance or node action.
  instances.[N].current_actions.[N].type
    string    Instance or node action type.
  instances.[N].current_actions.[N].job_id
    string    Task ID of the instance or node action.
  instances.[N].current_actions.[N].status
    string    Instance or node action status.
  instances.[N].current_actions.[N].created_at
    integer    Time when the instance or node action was created.
  instances.[N].current_actions.[N].updated_at
    integer    Time when the instance or node action was updated.
  instances.[N].volume_type
    string    Storage type.
  instances.[N].server_type
    string    Server type.
  instances.[N].enterprise_project_id
    string    Enterprise project ID. This parameter is mandatory when the enterprise project is enabled.
  instances.[N].dedicated_resource_id
    string    Dedicated resource pool ID. This parameter is only available when the dedicated resource pool is enabled.
  instances.[N].network.vpc_id
    string    VPC ID.
  instances.[N].network.sub_net_id
    string    Subnet ID.
  instances.[N].network.security_group_id
    string    Security group ID.
  instances.[N].ch_master_node_id
    string    ClickHouse primary node ID.
  instances.[N].node_num
    integer    Number of nodes.
  max_htap_instance_num_of_taurus
    integer    Maximum number of HTAP instances that can be created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "alter_order_id": "",
      "available_zones": [
        {
          "az_type": "Center",
          "code": "cn-southwest-244b",
          "description": "az2"
        }
      ],
      "ch_master_node_id": null,
      "create_at": 1711094408228,
      "current_actions": [],
      "data_ips": {
        "node_id": "36d62cd6a77a4e80a335077867e7912bno16",
        "node_ip": "192.168.0.207",
        "node_name": "htap-1244_shard01_node01"
      },
      "data_vip": "192.168.0.207",
      "data_vip_v6": null,
      "dedicated_resource_id": "",
      "engine_name": "star-rocks",
      "engine_version": "3.1.6",
      "enter_prise_project_id": "0",
      "ha_mode": "Single",
      "id": "bfc970d8e9b34a399b4c422aabe11409in17",
      "instance_state": {
        "create_fail_error_code": null,
        "fail_message": null,
        "instance_status": "normal",
        "wait_restart_for_params": false
      },
      "is_frozen": false,
      "name": "htap-fjld",
      "network": {
        "security_group_id": "",
        "sub_net_id": "8926baca-467a-4556-8603-b4077805ff9d",
        "vpc_id": "f7876b94-3696-419b-a609-161de4b42d59"
      },
      "node_num": 2,
      "order_id": null,
      "pay_model": "0",
      "port": 3306,
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "proxy_ips": [],
      "server_type": "KVM",
      "volume_type": "SSD"
    },
    {
      "alter_order_id": "",
      "available_zones": [
        {
          "az_type": "Center",
          "code": "cn-southwest-244b",
          "description": "az2"
        }
      ],
      "ch_master_node_id": null,
      "create_at": 1711094228737,
      "current_actions": [],
      "data_ips": [
        "192.168.0.201"
      ],
      "data_vip": "192.168.0.201",
      "data_vip_v6": null,
      "dedicated_resource_id": "",
      "engine_name": "star-rocks",
      "engine_version": "3.1.6",
      "enter_prise_project_id": "0",
      "ha_mode": "Single",
      "id": "656c539296bd47b49fe29983368b9fb2in17",
      "instance_state": {
        "create_fail_error_code": null,
        "fail_message": null,
        "instance_status": "normal",
        "wait_restart_for_params": false
      },
      "is_frozen": false,
      "name": "HTAP-1711093893",
      "network": {
        "security_group_id": "",
        "sub_net_id": "8926baca-467a-4556-8603-b4077805ff9d",
        "vpc_id": "f7876b94-3696-419b-a609-161de4b42d59"
      },
      "node_num": 2,
      "order_id": null,
      "pay_model": "0",
      "port": 3306,
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "proxy_ips": [],
      "server_type": "KVM",
      "volume_type": "SSD"
    },
    {
      "alter_order_id": "",
      "available_zones": [
        {
          "az_type": "Center",
          "code": "cn-southwest-244b",
          "description": "az2"
        }
      ],
      "ch_master_node_id": null,
      "create_at": 1711075260516,
      "current_actions": [],
      "data_ips": [
        "192.168.0.183",
        "192.168.0.7",
        "192.168.0.41"
      ],
      "data_vip": "192.168.0.249",
      "data_vip_v6": null,
      "dedicated_resource_id": "",
      "engine_name": "star-rocks",
      "engine_version": "3.1.6",
      "enter_prise_project_id": "0",
      "ha_mode": "Cluster",
      "id": "04c48d11f0d24c8d8aee254981a3b94fin17",
      "instance_state": {
        "create_fail_error_code": null,
        "fail_message": null,
        "instance_status": "normal",
        "wait_restart_for_params": false
      },
      "is_frozen": false,
      "name": "htap-fjlc",
      "network": {
        "security_group_id": "",
        "sub_net_id": "8926baca-467a-4556-8603-b4077805ff9d",
        "vpc_id": "f7876b94-3696-419b-a609-161de4b42d59"
      },
      "node_num": 6,
      "order_id": null,
      "pay_model": "0",
      "port": 3306,
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "proxy_ips": [],
      "server_type": "KVM",
      "volume_type": "SSD"
    },
    {
      "alter_order_id": "",
      "available_zones": [
        {
          "az_type": "Center",
          "code": "cn-southwest-244b",
          "description": "az2"
        }
      ],
      "ch_master_node_id": null,
      "create_at": 1711021269903,
      "current_actions": [],
      "data_ips": [
        "192.168.0.151",
        "192.168.0.209"
      ],
      "data_vip": "192.168.0.209",
      "data_vip_v6": null,
      "dedicated_resource_id": "",
      "engine_name": "star-rocks",
      "engine_version": "3.1.6",
      "enter_prise_project_id": "0",
      "ha_mode": "Single",
      "id": "f2d2441a88384023b2e30f0b600a0013in17",
      "instance_state": {
        "create_fail_error_code": null,
        "fail_message": null,
        "instance_status": "normal",
        "wait_restart_for_params": false
      },
      "is_frozen": false,
      "name": "htap-fjlb",
      "network": {
        "security_group_id": "",
        "sub_net_id": "8926baca-467a-4556-8603-b4077805ff9d",
        "vpc_id": "f7876b94-3696-419b-a609-161de4b42d59"
      },
      "node_num": 2,
      "order_id": null,
      "pay_model": "0",
      "port": 3306,
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "proxy_ips": [],
      "server_type": "KVM",
      "volume_type": "SSD"
    }
  ],
  "max_htap_instance_num_of_taurus": 10,
  "total": 4
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
