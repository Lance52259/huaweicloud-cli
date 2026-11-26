# ListStarrocksInstanceInfo

查询StarRocks实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/{{starrocks_instance_id}}`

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
  --starrocks_instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ListStarrocksInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value --starrocks_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "actions": [],
      "az_mode": "single",
      "backup_used_space": null,
      "bak_expected_start_time": null,
      "bak_keep_day": null,
      "bak_period": null,
      "be_node_volume_code": "gaussdb.sr.evs.ultrahighio",
      "be_node_volume_size": "50000000000",
      "can_enable_public_access": false,
      "cluster_mode": "Cluster",
      "create_at": 1711421838049,
      "create_fail_error_code": "500000",
      "current_backup_node_id": null,
      "data_store_type": "star-rocks",
      "data_store_version": "3.1.6.0",
      "data_store_version_id": "38197973-8895-36ed-b853-52daeefb6d3a",
      "data_vip": "10.0.0.156,10.0.0.179,10.0.0.199,10.0.0.152",
      "db_port": "3306",
      "db_user": null,
      "dedicated_resource_id": null,
      "delete_at": null,
      "enterprise_project_id": "0",
      "fe_node_volume_code": "gaussdb.sr.evs.ultrahighio",
      "fe_node_volume_size": "50000000000",
      "frozen_time": null,
      "groups": [
        {
          "group_node_type": "fe",
          "group_type_name": "starrocks",
          "id": "73a7c579381041e1867e9facdf11ca7egr17",
          "name": "htap-7ef5_fe_shard01",
          "nodes": [
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "21f14a5974a540f2afb541eaf6e90107no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node04",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.156",
              "traffic_ipv6": "",
              "type": "fe-follower",
              "update_at": 1711422776266,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "60c7b1dda3c14366b9e6314de0be905bno17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node03",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.179",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "fe-follower",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "c786d7b2593645ffac4544a3107943b4no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node02",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.199",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "fe-follower",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
              "flavor_ref": "gaussdb.sr-fe.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "ffb9f510f9934b0384789a2a4652d3e0no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_fe_shard01_node01",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "abnormal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.152",
              "traffic_ipv6": "",
              "type": "fe-leader",
              "update_at": 1711422932204,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            }
          ]
        },
        {
          "group_node_type": "be",
          "group_type_name": "starrocks",
          "id": "bf50855824c9485f9368845dfb4457dcgr17",
          "name": "htap-7ef5_be_shard01",
          "nodes": [
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "98e7f36d39fb4d9ca7c92c8c1fa4991ano17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node02",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.202",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711422835209,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "be254b607c5e4f3d97c4d7886043e5bcno17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node03",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.115",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            },
            {
              "actions": [],
              "az_code": "cn-southwest-244d",
              "az_description": "az4",
              "az_type": "Center",
              "cpu": "4",
              "create_at": 1711421838049,
              "datastore": {
                "id": "38197973-8895-36ed-b853-52daeefb6d3a",
                "type": "star-rocks",
                "version": "3.1.6.0"
              },
              "db_port": 3306,
              "flavor_id": "de565db8-0a96-37ea-9388-61167624712c",
              "flavor_ref": "gaussdb.sr-be.xlarge.x86.4",
              "frozen_flag": 0,
              "iass_flavor_ref": "c6.xlarge.4",
              "id": "c8899a3a68184de6a7fd140028392b27no17",
              "max_connections": "0",
              "mem": "16",
              "name": "htap-7ef5_be_shard01_node01",
              "need_restart": false,
              "order_id": null,
              "param_group": null,
              "pay_model": "0",
              "period": "null",
              "priority": 1,
              "region_code": "cn-southwest-244",
              "sg_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
              "status": "normal",
              "subnet_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
              "traffic_ip": "10.0.0.17",
              "traffic_ipv6": "",
              "traffic_vip": "",
              "traffic_vipv6": "",
              "type": "be",
              "update_at": 1711421838049,
              "volume": {
                "iops": null,
                "size": "50000000000",
                "type": "SSD",
                "used": null
              },
              "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
            }
          ]
        }
      ],
      "id": "b6280c323ce449f2ad02af74e21f3dc5in17",
      "is_frozen": 0,
      "name": "htap-7ef5",
      "new_version_available": false,
      "ops_window": {
        "end_time": "22:00",
        "period": null,
        "start_time": "18:00"
      },
      "param_group": null,
      "pay_model": "0",
      "port_info": {
        "mysql_port": 3306
      },
      "project_id": "23a50154cf494ec9ad6883979a12db0a",
      "public_ip": "",
      "ssl_option": false,
      "status": "abnormal",
      "support_data_replication": true,
      "tags_info": {
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": []
      },
      "time_zone": "UTC+08:00",
      "update_at": 1711423400451,
      "users_sync_switch_on": false
    }
  ]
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
