# ListInstances

根据指定条件查询实例列表和详情。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    optional    string    query    数据库版本类型。取值为“DDS-Community”。
  --id
    optional    string    query    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --limit
    optional    integer    query    查询实例个数上限值。
    取值范围：1~100。不传该参数时，默认查询前100条实例信息。
  --mode
    optional    string    query    实例类型。
    - 取值为“Sharding”，表示集群实例。
    - 取值为“ReplicaSet”，表示副本集实例。
    - 取值为“Single”，表示单节点实例。
  --name
    optional    string    query    实例名称。
    如果name以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的name精确匹配查询。
    - “*”为系统保留字符，不能只传入该字符。
  --offset
    optional    integer    query    索引位置偏移量，表示从指定project ID下最新的实例创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的实例信息。
    取值大于或等于0。不传该参数时，查询偏移量默认为0，表示从最新的实例创建时间对应的实例开始查询。
  --subnet_id
    optional    string    query    子网的网络ID。可登录虚拟私有云控制台界面，获取DDS实例所在虚拟私有云下子网的网络ID。
  --tags
    optional    string    query    根据实例标签键值对进行查询。{key}表示标签键，{value}表示标签值，最多包含20组。key不可以为空或重复，value可以为空。如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，表示查询同时包含指定标签键值对的实例。
  --vpc_id
    optional    string    query    虚拟私有云ID。可登录虚拟私有云控制台界面，获取DDS实例所在虚拟私有云的ID。
```

## 请求示例

1. 执行 `hcloud DDS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "mode": "value",
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "tags": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud DDS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    实例名称。
  instances.[N].remark
    string    实例备注。
  instances.[N].status
    string    实例状态。
    取值：
    - normal，表示实例正常。
    - abnormal，表示实例异常。
    - creating，表示实例创建中。
    - frozen，表示实例被冻结。
    - data_disk_full，表示实例磁盘已满。
    - createfail，表示实例创建失败。
    - enlargefail，表示实例扩容节点个数失败。
  instances.[N].port
    string    数据库端口号。文档数据库实例支持的端口号范围为2100～9500。
  instances.[N].mode
    string    实例类型。与请求参数相同。
  instances.[N].region
    string    实例所在区域。
  instances.[N].datastore.type
    string    数据库引擎。
  instances.[N].datastore.version
    string    数据库版本号。
  instances.[N].datastore.patch_available
    boolean    是否有补丁版本的数据库支持升级，返回true时可以通过升级补丁接口进行数据库升级，否则不允许升级补丁。
  instances.[N].datastore.whole_version
    string    数据库的完整版本号。
  instances.[N].engine
    string    存储引擎。取值为“wiredTiger”。
  instances.[N].created
    string    实例创建时间。
  instances.[N].updated
    string    实例操作最新变更的时间。
  instances.[N].db_user_name
    string    默认用户名。取值为“rwuser”。
  instances.[N].ssl
    integer    是否开启SSL安全连接。
    - 取值为“1”，表示开启。
    - 取值为“0”，表示不开启。
  instances.[N].vpc_id
    string    虚拟私有云ID。
  instances.[N].subnet_id
    string    子网ID。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。当前时间指UTC时间。
  instances.[N].backup_strategy.keep_days
    integer    已生成备份文件可以保存的天数。取值范围：0~732。
  instances.[N].pay_mode
    string    计费方式。
    - 取值为“0”，表示按需计费。
    - 取值为“1”，表示包年/包月计费。
  instances.[N].maintenance_window
    string    系统可维护时间窗。
  instances.[N].groups.[N].type
    string    节点类型。
    取值：
    - shard
    - config
    - mongos
    - replica
    - single
  instances.[N].groups.[N].id
    string    组ID。节点类型为shard和config时，该参数有效。
  instances.[N].groups.[N].name
    string    组名称。节点类型为shard和config时，该参数有效。
  instances.[N].groups.[N].status
    string    组状态。节点类型为shard和config时，该参数有效。
  instances.[N].groups.[N].volume.size
    string    磁盘大小。单位：GB。
  instances.[N].groups.[N].volume.used
    string    磁盘使用量。单位：GB。
  instances.[N].groups.[N].nodes.[N].id
    string    节点ID。
  instances.[N].groups.[N].nodes.[N].name
    string    节点名称。
  instances.[N].groups.[N].nodes.[N].status
    string    节点状态。
  instances.[N].groups.[N].nodes.[N].role
    string    节点角色。
    取值：
    - master，mongos节点返回该值。
    - Primary，shard组主节点、config组主节点、副本集主节点、单节点返回该值。
    - Secondary，shard组备节点、config组备节点、副本集备节点返回该值。
    - Hidden，shard组隐藏节点、config组隐藏节点、副本集隐藏节点返回该值。
    - unknown，节点异常时返回该值。
  instances.[N].groups.[N].nodes.[N].private_ip
    string    节点内网IP。该参数仅针对集群实例的mongos节点、副本集实例、以及单节点实例有效，且在弹性云服务器创建成功后参数值存在，否则，值为""。
  instances.[N].groups.[N].nodes.[N].public_ip
    string    绑定的外网IP。该参数值为""。该参数仅针对集群实例的mongos节点、副本集实例的主节点和备节点、以及单节点实例有效。
  instances.[N].groups.[N].nodes.[N].spec_code
    string    资源规格编码。
  instances.[N].groups.[N].nodes.[N].availability_zone
    string    可用区。
  instances.[N].groups.[N].nodes.[N].nat_gateway_id
    string    **参数解释：**
    公网NAT网关实例的ID。可以调用“查询公网NAT网关列表”接口获取。
    **取值范围：**
    不涉及。
  instances.[N].groups.[N].nodes.[N].external_service_port
    integer    **参数解释：**
    弹性公网IP对外提供服务的端口号。
    **取值范围：**
    1~65535。
  instances.[N].disk_encryption_id
    string    磁盘加密的密钥ID。
  instances.[N].enterprise_project_id
    string    企业项目ID。取值为“0”，表示为default企业项目。
  instances.[N].time_zone
    string    时区。
  instances.[N].dss_pool_id
    string    专属存储池ID。
  instances.[N].actions.[N]
    array<string>    实例正在执行的动作。
  instances.[N].order_id
    string    订单ID，仅包周期场景返回。
  instances.[N].tags.[N].key
    string    标签键。
  instances.[N].tags.[N].value
    string    标签值。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "actions": [
        "CREATE"
      ],
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "16:00-17:00"
      },
      "created": "2019-01-17T07:05:52",
      "datastore": {
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4dd",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": {
        "nodes": [
          {
            "availability_zone": "bbb",
            "id": "233eaac9c6f245c0bb9c2d21eea12d1bno02",
            "name": "dds-efa6_replica_node_2",
            "private_ip": "192.168.0.174",
            "public_ip": "",
            "role": "Primary",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          },
          {
            "availability_zone": "bbb",
            "id": "d57d76d6320a4a7b86db82c317550c4ano02",
            "name": "dds-efa6_replica_node_1",
            "private_ip": "192.168.0.39",
            "public_ip": "",
            "role": "Hidden",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          },
          {
            "availability_zone": "bbb",
            "id": "f46b0a1cf4d9400e9fd7af17f8742d37no02",
            "name": "dds-efa6_replica_node_3",
            "private_ip": "192.168.0.176",
            "public_ip": "",
            "role": "Secondary",
            "spec_code": "dds.s2.medium.4.shard",
            "status": "normal"
          }
        ],
        "type": "replica",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "8436a91546294036b75931e879882200in02",
      "maintenance_window": "02:00-06:00",
      "mode": "ReplicaSet",
      "name": "dds-efa6",
      "pay_mode": 0,
      "port": 8635,
      "region": "cn-xianhz-1",
      "remark": "test",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:05:47",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    },
    {
      "actions": [
        "CREATE"
      ],
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "17:00-18:00"
      },
      "created": "2019-01-17T07:04:39",
      "datastore": {
        "patch_available": false,
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": {
        "nodes": [
          {
            "availability_zone": "bbb",
            "id": "bd4dccbd53ae48d5bd3046bebf715079no02",
            "name": "dds-5699_single_node_1",
            "private_ip": "192.168.0.9",
            "public_ip": "",
            "role": "Primary",
            "spec_code": "dds.mongodb.c6.medium.4.single",
            "status": "normal"
          }
        ],
        "type": "single",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "d77905385f114217b75ae7d6ab9a7588in02",
      "maintenance_window": "02:00-06:00",
      "mode": "Single",
      "name": "dds-5699",
      "pay_mode": 0,
      "port": 8635,
      "region": "cn-xianhz-1",
      "remark": "测试",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:04:33",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    },
    {
      "actions": [
        "CREATE"
      ],
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "created": "2019-01-17T07:04:37",
      "datastore": {
        "type": "DDS-Community",
        "version": "3.4"
      },
      "db_user_name": "rwuser",
      "engine": "wiredTiger",
      "enterprise_project_id": "0",
      "groups": [
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "a742c13a284949adad177672e8a0f01cno02",
              "name": "dds-32f4_mongos_node_1",
              "private_ip": "192.168.0.56",
              "public_ip": "",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.mongos",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "d4f66666b1d64ab28719da0526341c7eno02",
              "name": "dds-32f4_mongos_node_2",
              "private_ip": "192.168.0.185",
              "public_ip": "",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.mongos",
              "status": "normal"
            }
          ],
          "type": "mongos"
        },
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "0e9abaebe5974b63a5b221de6ee34cfeno02",
              "name": "dds-32f4_shard_2_node_3",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "1d7f4c5476c04cc187f920925c2b601fno02",
              "name": "dds-32f4_shard_2_node_2",
              "role": "Hidden",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "3dd2cce03da54fc08f10651cbfea778dno02",
              "name": "dds-32f4_shard_2_node_1",
              "role": "Secondary",
              "spec_code": "dds.mongodb.c6.medium.4.shard",
              "status": "normal"
            }
          ],
          "type": "shard",
          "volume": {
            "size": 10,
            "used": 0.33
          }
        },
        {
          "nodes": [
            {
              "availability_zone": "bbb",
              "id": "7422f7331b714ac39aa647a1ec968d33no02",
              "name": "dds-32f4_config_node_2",
              "role": "Primary",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "9e3b343151044eda91ddb8a42ae5cbefno02",
              "name": "dds-32f4_config_node_3",
              "role": "Hidden",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            },
            {
              "availability_zone": "bbb",
              "id": "c0053ca460ac4889841ffb14a886ec54no02",
              "name": "dds-32f4_config_node_1",
              "role": "Secondary",
              "spec_code": "dds.mongodb.c6.large.2.config",
              "status": "normal"
            }
          ],
          "type": "config",
          "volume": {
            "size": 10,
            "used": 0.33
          }
        }
      ],
      "id": "9136fd2a9fcd405ea4674276ce36dae8in02",
      "maintenance_window": "02:00-06:00",
      "mode": "Sharding",
      "name": "dds-32f4",
      "pay_mode": 0,
      "port": 8635,
      "region": "cn-xianhz-1",
      "remark": 123,
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "tags": [
        {
          "key": "dds001",
          "value": "dds001"
        }
      ],
      "time_zone": "",
      "updated": "2019-01-17T07:04:31",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
