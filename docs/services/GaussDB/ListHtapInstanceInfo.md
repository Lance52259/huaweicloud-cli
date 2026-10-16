# ListHtapInstanceInfo

查询HTAP实例列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/htap`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    TaurusDB实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ListHtapInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    HTAP实例个数。
  instances.[N].id
    string    HTAP实例ID，严格匹配UUID规则。
  instances.[N].name
    string    HTAP实例名。
  instances.[N].engine_name
    string    HTAP数据库引擎名。
  instances.[N].engine_version
    string    HTAP数据库引擎版本。
  instances.[N].project_id
    string    租户在某一region下的project ID
  instances.[N].instance_state.instance_status
    string    HTAP实例状态。
  instances.[N].instance_state.create_fail_error_code
    string    HTAP实例创建失败错误码。
  instances.[N].instance_state.fail_message
    string    HTAP实例创建失败错误信息。
  instances.[N].instance_state.wait_restart_for_params
    boolean    是否需要重启更新参数。
  instances.[N].create_at
    integer    HTAP实例创建时间。
  instances.[N].is_frozen
    boolean    HTAP实例是否冻结。
  instances.[N].ha_mode
    string    HTAP实例部署模式。
  instances.[N].pay_model
    string    计费模式。当前仅支持按需计费。
    0：按需计费
    1：包周期
  instances.[N].order_id
    string    包周期计费订单ID。
  instances.[N].alter_order_id
    string    包周期计费备用订单ID。
  instances.[N].data_vip
    string    读写内网地址。
  instances.[N].readable_node_infos.[N].data_ip
    string    可读节点IP。
  instances.[N].readable_node_infos.[N].node_id
    string    可读节点ID。
  instances.[N].readable_node_infos.[N].node_name
    string    可读节点名称。
  instances.[N].proxy_ips.[N]
    array<string>    代理IP。
  instances.[N].data_vip_v6
    string    读写内网地址IPV6。
  instances.[N].port
    integer    数据库访问端口。
  instances.[N].available_zones.[N].code
    string    可用区码。
  instances.[N].available_zones.[N].description
    string    可用区描述。
  instances.[N].available_zones.[N].az_type
    string    可用区类型。
  instances.[N].current_actions.[N].id
    string    实例或节点动作ID。
  instances.[N].current_actions.[N].action
    string    实例或节点动作名称。
  instances.[N].current_actions.[N].object_id
    string    实例或节点动作对象ID。
  instances.[N].current_actions.[N].type
    string    实例或节点动作类型。
  instances.[N].current_actions.[N].job_id
    string    实例或节点动作任务ID。
  instances.[N].current_actions.[N].status
    string    实例或节点动作状态。
  instances.[N].current_actions.[N].created_at
    integer    实例或节点动作创建时间。
  instances.[N].current_actions.[N].updated_at
    integer    实例或节点动作更新时间。
  instances.[N].volume_type
    string    存储类型。
  instances.[N].server_type
    string    服务器类型。
  instances.[N].enterprise_project_id
    string    企业项目ID。如果帐户开通企业项目服务则该参数必选，未开启该参数不可选。
  instances.[N].dedicated_resource_id
    string    专属资源池ID，只有开通专属资源池后才支持此参数。
  instances.[N].network.vpc_id
    string    虚拟私有云ID。
  instances.[N].network.sub_net_id
    string    子网ID。
  instances.[N].network.security_group_id
    string    安全组ID。
  instances.[N].ch_master_node_id
    string    ClickHouse主节点ID。
  instances.[N].node_num
    integer    节点个数。
  max_htap_instance_num_of_taurus
    integer    最大HTAP实例个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
