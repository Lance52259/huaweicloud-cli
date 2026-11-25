# ListHtapInstanceInfo

查询HTAP实例列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/htap`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构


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
