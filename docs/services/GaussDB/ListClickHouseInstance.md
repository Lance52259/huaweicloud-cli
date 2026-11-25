# ListClickHouseInstance

查询实例详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/{{clickhouse_instance_id}}`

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
  --clickhouse_instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
  --instance_id
    required    string    path    TaurusDB实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ListClickHouseInstance --cli-profile=profileName --project_id=value --clickhouse_instance_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": {
    "actions": [],
    "az_mode": "single",
    "backup_used_space": null,
    "bak_expected_start_time": null,
    "bak_keep_day": null,
    "bak_period": null,
    "can_enable_public_access": false,
    "cluster_mode": "Single",
    "create_at": 1714099209183,
    "create_fail_error_code": "",
    "current_backup_node_id": null,
    "datastore_type": "click-house",
    "datastore_version": "1.23.3.24",
    "datastore_version_id": "6a9e233f-e7da-3e81-b12f-7a41a8689250",
    "db_port": "3306",
    "db_user": null,
    "dedicated_resource_id": null,
    "delete_at": null,
    "enterprise_project_id": null,
    "frozen_time": null,
    "groups": [
      {
        "group_type_name": "clickhouse",
        "id": "f3f95d4a837f42ee921760f3c7a0e730gr16",
        "name": "htap-1fb3_shard01",
        "nodes": [
          {
            "az_code": "cn-southwest-244b",
            "az_description": "可用区2",
            "az_type": "Center",
            "cpu": "4",
            "create_at": 1714099209183,
            "datastore": {
              "id": "6a9e233f-e7da-3e81-b12f-7a41a8689250",
              "type": "click-house",
              "version": "1.23.3.24"
            },
            "db_port": 3306,
            "flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
            "flavor_ref": "gaussdb.ch.xlarge.x86.4",
            "frozen_flag": 0,
            "iass_flavor_ref": "c3.xlarge.4",
            "id": "8f23427bf3764627bca1ee40e2364abfno16",
            "max_connections": "0",
            "mem": "16",
            "name": "htap-1fb3_shard01_node01",
            "need_restart": false,
            "order_id": "",
            "pay_model": "0",
            "period": "null",
            "priority": 1,
            "region": "cn-southwest-244",
            "sg_id": "",
            "status": "normal",
            "subnet_id": "072e022f-13aa-4c8f-8d64-492cfd123305",
            "traffic_ip": "192.168.0.55",
            "traffic_ipv6": "",
            "traffic_vip": "",
            "traffic_vipv6": "",
            "type": "master",
            "update_at": 1714099209183,
            "volume": {
              "size": "50000000000",
              "type": "SSD"
            },
            "vpc_id": "134c4042-1a1f-4cb8-8258-219a2f6c0d4d"
          }
        ]
      }
    ],
    "id": "f8d286fa7db44f51aed30ed7eb6da007in16",
    "is_frozen": 0,
    "master_az_code": null,
    "name": "htap-1fb3",
    "new_version_available": false,
    "ops_window": {
      "end_time": "22:00",
      "period": null,
      "start_time": "18:00"
    },
    "param_group": {
      "id": "1661d4eddd4444dd8447992e74fa3b3epr16",
      "name": "Default-clickhouse"
    },
    "pay_model": null,
    "port_info": {
      "http_port": 8123,
      "https_port": 8443,
      "mysql_port": 3306,
      "tep_port": 9000,
      "tep_secure_port": 9440
    },
    "project_id": "23a50154cf494ec9ad6883979a12db0a",
    "public_ip": "",
    "ssl_option": true,
    "status": "normal",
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
    "update_at": 1714099209781,
    "volume_code": "gaussdb.ch.evs.ultrahighio"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
