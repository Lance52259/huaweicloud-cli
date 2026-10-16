# ListClickHouseInstance

查询实例详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/{{clickhouse_instance_id}}`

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance.id
    string    实例ID。
  instance.name
    string    实例名称。
  instance.project_id
    string    租户在某一Region下的project ID。
  instance.public_ip
    string    公网访问IP。
  instance.can_enable_public_access
    boolean    是否可公网访问。
  instance.current_backup_node_id
    string    备份节点ID。
  instance.cluster_mode
    string    部署模式。
    取值范围：
    - Single：单机
    - Ha：主备
  instance.status
    string    实例状态。
  instance.is_frozen
    integer    是否冻结。
    取值范围：
    - 0：不冻结
    - 1：冻结
  instance.frozen_time
    string    冻结时间。
  instance.db_user
    string    默认用户。
  instance.bak_period
    string    备份周期。
  instance.bak_keep_day
    integer    备份保存天数。
  instance.bak_expected_start_time
    string    备份预计开始时间。
  instance.datastore_version_id
    string    数据库版本ID。
  instance.datastore_version
    string    数据库版本。
  instance.datastore_type
    string    数据库引擎。
  instance.create_at
    integer    实例创建时间。
  instance.update_at
    integer    实例更新时间。
  instance.delete_at
    integer    实例删除时间。
  instance.db_port
    string    数据库端口号。取值范围0~65535。
  instance.param_group.id
    string    参数ID。
  instance.param_group.name
    string    参数名。
  instance.actions.[N].id
    string    实例动作ID。
  instance.actions.[N].action
    string    实例动作名称。
  instance.actions.[N].object_id
    string    实例动作对象ID。
  instance.actions.[N].type
    string    实例动作类型。
  instance.actions.[N].job_id
    string    实例动作任务ID。
  instance.actions.[N].status
    string    实例动作状态。
  instance.actions.[N].created_at
    integer    实例动作创建时间。
  instance.actions.[N].updated_at
    integer    实例动作更新时间。
  instance.create_fail_error_code
    string    实例创建失败错误码。
  instance.groups.[N].id
    string    分组ID。
  instance.groups.[N].name
    string    分组名。
  instance.groups.[N].group_type_name
    string    实例分组类型名，现在只支持clickhouse。
  instance.groups.[N].nodes.[N].id
    string    实例节点ID。
  instance.groups.[N].nodes.[N].name
    string    实例节点名。
  instance.groups.[N].nodes.[N].type
    string    实例节点类型。
    取值范围：
    - master：主节点
    - slave：备节点
  instance.groups.[N].nodes.[N].status
    string    实例节点状态。
  instance.groups.[N].nodes.[N].period
    string    实例节点周期。
  instance.groups.[N].nodes.[N].volume.type
    string    实例节点存储类型。
    取值范围：
    - SSD：超高IO
    - ESSD：极速型SSD
  instance.groups.[N].nodes.[N].volume.size
    string    实例节点存储大小。
  instance.groups.[N].nodes.[N].volume.used
    string    实例节点存储使用大小。
  instance.groups.[N].nodes.[N].volume.iops
    integer    实例节点存储IOPS大小。
  instance.groups.[N].nodes.[N].cpu
    string    实例节点cpu数量。
  instance.groups.[N].nodes.[N].mem
    string    实例节点内存大小（GB）。
  instance.groups.[N].nodes.[N].datastore.id
    string    引擎ID。
  instance.groups.[N].nodes.[N].datastore.type
    string    引擎类型，现在只支持click-house。
  instance.groups.[N].nodes.[N].datastore.version
    string    引擎版本。
  instance.groups.[N].nodes.[N].priority
    integer    节点优先级。
  instance.groups.[N].nodes.[N].frozen_flag
    integer    冻结标志。
    取值范围：
    - 0：不冻结
    - 1：冻结
  instance.groups.[N].nodes.[N].db_port
    integer    数据库端口号。取值范围：0~65535。
  instance.groups.[N].nodes.[N].pay_model
    string    支付模式。
    取值范围：
    - 0：按需计费
    - 1：包周期
  instance.groups.[N].nodes.[N].order_id
    string    包周期订单ID。
  instance.groups.[N].nodes.[N].traffic_ip
    string    节点数据ip。
  instance.groups.[N].nodes.[N].traffic_ipv6
    string    节点数据ipv6。
  instance.groups.[N].nodes.[N].traffic_vip
    string    节点数据vip。
  instance.groups.[N].nodes.[N].traffic_vipv6
    string    节点数据vipV6。
  instance.groups.[N].nodes.[N].az_code
    string    可用区。
  instance.groups.[N].nodes.[N].az_description
    string    可用区描述。
  instance.groups.[N].nodes.[N].az_type
    string    可用区类型。
  instance.groups.[N].nodes.[N].region
    string    节点所在区。
  instance.groups.[N].nodes.[N].create_at
    integer    节点创建时间。
  instance.groups.[N].nodes.[N].update_at
    integer    节点更新时间。
  instance.groups.[N].nodes.[N].flavor_id
    string    节点规格ID。
  instance.groups.[N].nodes.[N].flavor_ref
    string    节点规格码。
  instance.groups.[N].nodes.[N].iass_flavor_ref
    string    IASS规格码。
  instance.groups.[N].nodes.[N].max_connections
    string    公网最大连接数。
  instance.groups.[N].nodes.[N].vpc_id
    string    虚拟私有云ID。
  instance.groups.[N].nodes.[N].subnet_id
    string    子网ID。
  instance.groups.[N].nodes.[N].need_restart
    boolean    参数更新是否需要重启。
  instance.groups.[N].nodes.[N].sg_id
    string    安全组
  instance.ops_window.period
    string    时间窗周期。
  instance.ops_window.start_time
    string    时间窗开始时间。
  instance.ops_window.end_time
    string    时间窗结束时间。
  instance.tags_info.tags.[N].key
    string    标签键。
  instance.tags_info.tags.[N].value
    string    标签值。
  instance.tags_info.sys_tags.[N].key
    string    标签键。
  instance.tags_info.sys_tags.[N].value
    string    标签值。
  instance.time_zone
    string    时区。
  instance.backup_used_space
    string    备份使用空间。
  instance.az_mode
    string    可用区模式。
    取值范围：
    - single：单可用区
    - double：多可用区-
  instance.master_az_code
    string    主可用区。
  instance.enterprise_project_id
    string    企业项目ID。
  instance.port_info.tep_port
    integer    tep端口。取值范围：0~65535。
  instance.port_info.http_port
    integer    http端口。取值范围：0~65535。
  instance.port_info.mysql_port
    integer    MySql端口号。取值范围：0~65535。
  instance.port_info.https_port
    integer    https端口号。取值范围：0~65535。
  instance.port_info.tep_secure_port
    integer    tep安全端口。取值范围：0~65535。
  instance.volume_code
    string    磁盘规格码。
  instance.support_data_replication
    boolean    是否支持副本。
  instance.new_version_available
    boolean    是否有数据库新版本。
  instance.ssl_option
    boolean    SSL开关。
  instance.dedicated_resource_id
    string    专属资源池ID。
  instance.pay_model
    string    支付模式。
    取值范围：
    - 0：按需计费
    - 1：包周期-
```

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
