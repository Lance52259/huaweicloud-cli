# ListStarrocksInstanceInfo

查询StarRocks实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/{{starrocks_instance_id}}`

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
  --starrocks_instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ListStarrocksInstanceInfo --cli-profile=profileName --project_id=value --instance_id=value --starrocks_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID，严格匹配UUID规则。
  instances.[N].name
    string    创建的实例名称。
  instances.[N].project_id
    string    租户在某一Region下的project ID。
  instances.[N].public_ip
    string    公网访问IP。
  instances.[N].data_vip
    string    StarRocks FE节点类型数据IP（多个IP使用逗号分隔）
  instances.[N].can_enable_public_access
    boolean    是否可公网访问。
  instances.[N].current_backup_node_id
    string    备份节点ID。
  instances.[N].cluster_mode
    string    部署模式。
  instances.[N].status
    string    实例状态。
  instances.[N].is_frozen
    integer    是否冻结。
  instances.[N].frozen_time
    integer    冻结时间。
  instances.[N].db_user
    string    默认用户名。
  instances.[N].bak_period
    string    备份周期。
  instances.[N].bak_keep_day
    integer    备份保存天数。
  instances.[N].bak_expected_start_time
    integer    备份预计开始时间。
  instances.[N].data_store_version_id
    string    数据库版本ID。
  instances.[N].data_store_version
    string    数据库版本。
  instances.[N].data_store_type
    string    数据库引擎。
  instances.[N].create_at
    integer    实例创建时间。
  instances.[N].update_at
    integer    实例更新时间。
  instances.[N].delete_at
    integer    实例删除时间。
  instances.[N].db_port
    string    数据库端口号。
  instances.[N].param_group
    string    参数组。
  instances.[N].actions.[N].id
    string    实例或节点动作ID。
  instances.[N].actions.[N].action
    string    实例或节点动作名称。
  instances.[N].actions.[N].object_id
    string    实例或节点动作对象ID。
  instances.[N].actions.[N].type
    string    实例或节点动作类型。
  instances.[N].actions.[N].job_id
    string    实例或节点动作任务ID。
  instances.[N].actions.[N].status
    string    实例或节点动作状态。
  instances.[N].actions.[N].created_at
    integer    实例或节点动作创建时间。
  instances.[N].actions.[N].updated_at
    integer    实例或节点动作更新时间。
  instances.[N].create_fail_error_code
    string    实例创建失败错误码。
  instances.[N].users_sync_switch_on
    boolean    **参数解释**：
    
    账号同步开关状态。
    
    **取值范围**：
    
    - true：开启。
    - false：关闭。
  instances.[N].groups.[N].id
    string    分组ID。
  instances.[N].groups.[N].name
    string    分组名。
  instances.[N].groups.[N].nodes.[N].id
    string    实例节点ID。
  instances.[N].groups.[N].nodes.[N].name
    string    实例节点名。
  instances.[N].groups.[N].nodes.[N].type
    string    实例节点类型。
  instances.[N].groups.[N].nodes.[N].status
    string    节点状态。
    
    取值：
    
    值为“creating”，表示节点正在创建。
    
    值为“normal”，表示节点正常。
    
    值为“abnormal”，表示节点异常。
    
    值为“createfail”，表示节点创建失败。
  instances.[N].groups.[N].nodes.[N].period
    string    实例节点周期。
  instances.[N].groups.[N].nodes.[N].volume.type
    string    实例节点存储类型。
  instances.[N].groups.[N].nodes.[N].volume.size
    string    实例节点存储大小。
  instances.[N].groups.[N].nodes.[N].cpu
    string    实例节点cpu数量。
  instances.[N].groups.[N].nodes.[N].mem
    string    实例节点内存大小（GB）。
  instances.[N].groups.[N].nodes.[N].datastore.id
    string    数据库ID。
  instances.[N].groups.[N].nodes.[N].datastore.type
    string    数据库类型。
  instances.[N].groups.[N].nodes.[N].datastore.version
    string    数据库版本。
  instances.[N].groups.[N].nodes.[N].actions.[N].id
    string    实例或节点动作ID。
  instances.[N].groups.[N].nodes.[N].actions.[N].action
    string    实例或节点动作名称。
  instances.[N].groups.[N].nodes.[N].actions.[N].object_id
    string    实例或节点动作对象ID。
  instances.[N].groups.[N].nodes.[N].actions.[N].type
    string    实例或节点动作类型。
  instances.[N].groups.[N].nodes.[N].actions.[N].job_id
    string    实例或节点动作任务ID。
  instances.[N].groups.[N].nodes.[N].actions.[N].status
    string    实例或节点动作状态。
  instances.[N].groups.[N].nodes.[N].actions.[N].created_at
    integer    实例或节点动作创建时间。
  instances.[N].groups.[N].nodes.[N].actions.[N].updated_at
    integer    实例或节点动作更新时间。
  instances.[N].groups.[N].nodes.[N].priority
    integer    节点优先级。
  instances.[N].groups.[N].nodes.[N].frozen_flag
    integer    冻结标志。
  instances.[N].groups.[N].nodes.[N].db_port
    integer    数据库端口号。默认3306。
  instances.[N].groups.[N].nodes.[N].pay_model
    string    支付模式。
  instances.[N].groups.[N].nodes.[N].order_id
    string    订单号。
  instances.[N].groups.[N].nodes.[N].traffic_ip
    string    数据IP。
  instances.[N].groups.[N].nodes.[N].traffic_ipv6
    string    数据IPV6。
  instances.[N].groups.[N].nodes.[N].az_code
    string    可用区代码。
  instances.[N].groups.[N].nodes.[N].az_description
    string    可用区描述。
  instances.[N].groups.[N].nodes.[N].az_type
    string    可用区类型。
  instances.[N].groups.[N].nodes.[N].region_code
    string    实例所在区域。
  instances.[N].groups.[N].nodes.[N].create_at
    integer    节点创建时间。
  instances.[N].groups.[N].nodes.[N].update_at
    integer    节点更新时间。
  instances.[N].groups.[N].nodes.[N].flavor_id
    string    节点规格ID。
  instances.[N].groups.[N].nodes.[N].flavor_ref
    string    节点规格码。
  instances.[N].groups.[N].nodes.[N].iass_flavor_ref
    string    IASS规格码。
  instances.[N].groups.[N].nodes.[N].max_connections
    string    公网最大连接数。
  instances.[N].groups.[N].nodes.[N].vpc_id
    string    虚拟私有云ID。
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    子网ID。
  instances.[N].groups.[N].nodes.[N].need_restart
    boolean    参数更新是否需要重启。
  instances.[N].groups.[N].nodes.[N].sg_id
    string    安全组。
  instances.[N].groups.[N].nodes.[N].param_group.{*}.id
    string    参数组ID。
  instances.[N].groups.[N].nodes.[N].param_group.{*}.name
    string    参数组名。
  instances.[N].groups.[N].group_type_name
    string    实例分组类型名。
  instances.[N].groups.[N].group_node_type
    string    实例分组节点类型。
  instances.[N].ops_window.period
    string    时间窗周期。
  instances.[N].ops_window.start_time
    string    时间窗开始时间。
  instances.[N].ops_window.end_time
    string    时间窗结束时间。
  instances.[N].tags_info.tags.[N].key
    string    标签键。最大长度36个unicode字符。key不能为空或者空字符串，不能为空格。
    
    字符集：A-Z，a-z ，0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].tags_info.tags.[N].value
    string    标签值。最大长度43个unicode字符。可以为空字符串。
    
    字符集：A-Z，a-z ，0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].tags_info.sys_tags.[N].key
    string    标签键。最大长度36个unicode字符。key不能为空或者空字符串，不能为空格。
    
    字符集：A-Z，a-z ，0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].tags_info.sys_tags.[N].value
    string    标签值。最大长度43个unicode字符。可以为空字符串。
    
    字符集：A-Z，a-z ，0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].time_zone
    string    时区。
  instances.[N].backup_used_space
    string    备份使用空间。
  instances.[N].az_mode
    string    可用区模式。
    
    取值范围：
    
    - single：单可用区
    - multi：多可用区
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].port_info.mysql_port
    integer    MySQL端口号。默认3306。
  instances.[N].fe_node_volume_code
    string    FE节点磁盘类型。
  instances.[N].be_node_volume_code
    string    BE节点磁盘类型。
  instances.[N].fe_node_volume_size
    string    FE节点磁盘大小。
  instances.[N].be_node_volume_size
    string    BE节点磁盘大小。
  instances.[N].support_data_replication
    boolean    是否支持副本。
  instances.[N].new_version_available
    boolean    是否有数据库新版本。
  instances.[N].ssl_option
    boolean    SSL开关。
  instances.[N].dedicated_resource_id
    string    专属资源池ID，只有数据库实例属于专属资源池才会返回该参数。
  instances.[N].pay_model
    string    支付模式。
```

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
