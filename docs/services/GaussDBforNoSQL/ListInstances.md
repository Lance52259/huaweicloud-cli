# ListInstances

根据指定条件查询数据库实例列表和详情。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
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
    optional    string    query    **参数解释：**
    数据库类型。
    **约束限制：**
    不涉及。
    **取值范围：**
      - 取值为“cassandra”，表示查询GeminiDB Cassandra数据库实例。
      - 取值为“mongodb”，表示查询GeminiDB Mongo数据库实例。
      - 取值为“influxdb”，表示查询GeminiDB Influx数据库实例。
      - 取值为“redis”，表示查询GeminiDB Redis数据库实例。
      - 取值为“dynamodb”，表示查询GeminiDB兼容DynamoDB数据库实例。
      - 取值为“hbase”，表示查询GeminiDB HBase数据库实例。
    **默认取值：**
    如果不传该参数，表示查询所有数据库实例。
  --id
    optional    string    query    **参数解释：**
    实例ID。
    **约束限制：**
    如果id以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的id精确匹配查询。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    查询实例个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    不传该参数时，默认查询前100条实例信息。
  --mode
    optional    string    query    **参数解释：**
    实例类型。
    **约束限制：**
    不涉及。
    **取值范围：**
       -  取值为“Cluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis Proxy、GeminiDB HBase、GeminiDB兼容DynamoDB经典部署模式集群实例类型。 
       -  取值为“CloudNativeCluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis、GeminiDB HBase、GeminiDB兼容DynamoDB云原生部署模式集群实例类型。
       -  取值为“RedisCluster”，表示GeminiDB Redis Cluster经典部署模式集群实例类型。
       -  取值为“Replication”，表示GeminiDB Redis经典部署模式主备实例类型。 
       -  取值为“InfluxdbSingle”，表示GeminiDB Influx经典部署模式单节点实例类型。
       -  取值为“EnhancedCluster”，表示GeminiDB Influx经典部署模式集群增强实例类型。
       -  取值为“ReplicaSet”，表示GeminiDB Mongo副本集实例类型。
       -  如果不传datastore_type参数，自动忽略该参数设置。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    实例名称。
    **约束限制：**
    如果name以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的name精确匹配查询。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    索引位置偏移量 ，表示从指定project ID下最新的实例创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的实例信息。
    **约束限制：**
    取值大于或等于0。
    **取值范围：**
    不涉及。
    **默认取值：**
    不传该参数时，查询偏移量默认为0，表示从最新的实例创建时间对应的实例开始查询。
  --subnet_id
    optional    string    query    **参数解释：**
    子网的网络ID。获取方法如下：
       - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
       - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --vpc_id
    optional    string    query    **参数解释：**
    虚拟私有云ID。获取方法如下：
       - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
       - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListInstances --skeleton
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
    "vpc_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及。
  instances.[N].name
    string    **参数解释：**
    实例名称。
    **取值范围：**
    不涉及。
  instances.[N].status
    string    **参数解释：**
    实例状态。
    **取值范围：**
    - normal，表示实例正常。
    - abnormal，表示实例异常。
    - creating，表示实例创建中。
    - frozen，表示实例被冻结。
    - data_disk_full，表示实例磁盘已满。
    - createfail，表示实例创建失败。
    - enlargefail，表示实例扩容节点个数失败。
  instances.[N].port
    string    **参数解释：**
    数据库端口。
    **取值范围：**
    不涉及。
  instances.[N].region
    string    **参数解释：**
    实例所在区域。
    **取值范围：**
    不涉及。
  instances.[N].datastore.type
    string    数据库引擎。
  instances.[N].datastore.version
    string    数据库版本号。
  instances.[N].datastore.patch_available
    boolean    是否有补丁版本的数据库支持升级，返回true时可以通过升级补丁接口进行数据库升级，否则不允许升级补丁。
  instances.[N].datastore.whole_version
    string    数据库的完整版本号(目前只有GeminiDB Cassandra支持)。
  instances.[N].mode
    string    **参数解释：**
    实例类型。
    **取值范围：**
    与请求参数相同。
  instances.[N].product_type
    string    **参数解释：**
    产品类型。
    **取值范围：**
    GeminiDB Redis云原生部署模式集群涉及此字段，取值：
      -  Standard 标准型
      -  Capacity 容量型
  instances.[N].engine
    string    **参数解释：**
    存储引擎。
    **取值范围：**
    取值为“rocksDB”。
  instances.[N].created
    string    **参数解释：**
    实例创建时间。
    **取值范围：**
    不涉及。
  instances.[N].updated
    string    **参数解释：**
    实例操作最新变更的时间。
    **取值范围：**
    不涉及。
  instances.[N].db_user_name
    string    **参数解释：**
    默认用户名。
    **取值范围：**
    取值为“rwuser”。
  instances.[N].vpc_id
    string    **参数解释：**
    虚拟私有云ID。
    **取值范围：**
    不涉及。
  instances.[N].subnet_id
    string    **参数解释：**
    子网ID。
    **取值范围：**
    GeminiDB Cassandra 实例使用多个子网的场景，请参见表 ListInstancesNodeResult字段数据结构说明中的“subnet_id”。
  instances.[N].security_group_id
    string    **参数解释：**
    安全组ID。
    **取值范围：**
    不涉及。
  instances.[N].backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。当前时间指UTC时间。
  instances.[N].backup_strategy.keep_days
    integer    已生成备份文件可以保存的天数。取值范围：0~35。
  instances.[N].pay_mode
    string    **参数解释：**
    计费方式。
    **取值范围：**
    - 取值为“0”，表示按需计费。
    - 取值为“1”，表示包年/包月计费。
  instances.[N].maintenance_window
    string    **参数解释：**
    系统可维护时间窗。
    **取值范围：**
    不涉及。
  instances.[N].groups.[N].id
    string    组ID。
  instances.[N].groups.[N].status
    string    组状态。
  instances.[N].groups.[N].volume.size
    string    参数解释：
    磁盘大小。单位：GB。
    取值范围：
    不涉及。
  instances.[N].groups.[N].volume.used
    string    参数解释：
    磁盘使用量。单位：GB。
    取值范围：
    不涉及。
  instances.[N].groups.[N].volume.gift_size
    string    参数解释：
    赠送的磁盘大小。单位：GB。
    取值范围：
    不涉及。
  instances.[N].groups.[N].nodes.[N].id
    string    节点ID。
  instances.[N].groups.[N].nodes.[N].name
    string    节点名称。
  instances.[N].groups.[N].nodes.[N].status
    string    节点状态。
  instances.[N].groups.[N].nodes.[N].role
    string    节点角色。
    该参数仅对GeminiDB Mongo引擎的副本集实例有效。
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    节点所在的子网的ID。
  instances.[N].groups.[N].nodes.[N].private_ip
    string    节点内网IP。在弹性云服务器创建成功后参数值存在，否则，值为""。
  instances.[N].groups.[N].nodes.[N].public_ip
    string    绑定的公网IP。该参数仅针对绑定了公网IP的节点有效。
  instances.[N].groups.[N].nodes.[N].spec_code
    string    资源规格编码。关于实例的规格信息，请参见查询所有实例规格信息中响应参数“flavors.spec_code”的值。
  instances.[N].groups.[N].nodes.[N].availability_zone
    string    可用区。
  instances.[N].groups.[N].nodes.[N].support_reduce
    boolean    是否支持节点缩容。
    - true，表示该节点支持节点缩容。
    - false，表示该节点不支持节点缩容。
  instances.[N].enterprise_project_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    取值为“0”，表示为default企业项目。
  instances.[N].dedicated_resource_id
    string    **参数解释：**
    专属资源ID。只有数据库实例属于专属资源池才会返回该参数。
    **取值范围：**
    不涉及。
  instances.[N].time_zone
    string    **参数解释：**
    时区。
    **取值范围：**
    不涉及。
  instances.[N].actions.[N]
    array<string>    **参数解释：**
    实例正在执行的动作。
    **取值范围：**
    不涉及。
  instances.[N].disk_encryption_id
    string    **参数解释：**
    磁盘加密时的密钥ID。
    **取值范围：**
    不涉及。
  instances.[N].lb_ip_address
    string    **参数解释：**
    负载均衡ip。
    **取值范围：**
    只有存在负载均衡ip，才会返回该参数。
  instances.[N].lb_port
    string    **参数解释：**
    负载均衡端口。
    **取值范围：**
    只有存在负载均衡ip，才会返回该参数。
  instances.[N].availability_zone
    string    **参数解释：**
    实例可用区。
    **取值范围：**
    不涉及。
  instances.[N].dr_instance_id
    string    **参数解释：**
    容灾实例ID。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.role
    string    **参数解释：**
    双活角色。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.status
    string    **参数解释：**
    双活状态。
    **取值范围：**
    - normal：表示双活状态正常。
    - abnormal：表示双活状态异常。
  instances.[N].dual_active_info.destination_instance_id
    string    **参数解释：**
    双活对端实例id。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.destination_region
    string    **参数解释：**
    双活对端region。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.destination_instance_name
    string    **参数解释：**
    双活对端实例名称。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.destination_instance_node_num
    integer    **参数解释：**
    双活对端实例节点数量。
    **取值范围：**
    不涉及。
  instances.[N].dual_active_info.destination_instance_spec_code
    string    **参数解释：**
    双活对端实例规格。
    **取值范围：**
    不涉及。
  instances.[N].ccm_cert_info.cert_id
    string    **参数解释：**
    证书ID。
    **取值范围：**
    根据CCM证书列表接口获取证书ID。
  instances.[N].ccm_cert_info.cert_type
    string    **参数解释：**
    证书类型。
    **取值范围：**
      - PCA：CCM PCA 证书。
      - SSL：CCM SSL 证书。
  instances.[N].ssl
    string    **参数解释：**
    SSL安全连接启用情况。
    **取值范围：**
    - 取值为“0”表示未启用。
    - 取值为“1”表示已启用。
  instances.[N].backup_space_usage.backup_usage
    integer    **参数解释：**
    备份空间使用量。
    **取值范围：**
    不涉及。
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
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
      "availability_zone": "cn-north-4a,cn-north-4b,cn-north-4c",
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "16:00-17:00"
      },
      "created": "2019-01-17T07:05:52",
      "datastore": {
        "patch_available": false,
        "type": "cassandra",
        "version": "3.11",
        "whole_version": "3.11.3"
      },
      "db_user_name": "rwuser",
      "disk_encryption_id": "bc2039e1-1b93-47cc-9db0-3571a9866a98",
      "dr_instance_id": "7a0c5367976f4188aa17d70528a7b386in06",
      "dual_active_info": {
        "destination_instance_id": "be3eaef8555442a399046fd8ac02c392in06",
        "destination_instance_name": "geminidb-8779",
        "destination_instance_node_num": 2,
        "destination_instance_spec_code": "geminidb.cassandra-geminifs.large.4",
        "destination_region": "cn-north-4c",
        "status": "normal"
      },
      "engine": "rocksDB",
      "enterprise_project_id": "0",
      "groups": {
        "id": "0b0ff12541794e1084f6827e424be2d6gr06",
        "nodes": [
          {
            "availability_zone": "cn-north-4c",
            "id": "233eaac9c6f245c0bb9c2d21eea12d1bno06",
            "name": "nosql-efa6_priam_node_1",
            "private_ip": "192.168.0.174",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": false
          },
          {
            "availability_zone": "cn-north-4b",
            "id": "d57d76d6320a4a7b86db82c317550c4ano06",
            "name": "nosql-efa6_priam_node_2",
            "private_ip": "192.168.0.175",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": false
          },
          {
            "availability_zone": "cn-north-4a",
            "id": "f46b0a1cf4d9400e9fd7af17f8742d37no06",
            "name": "nosql-efa6_priam_node_3",
            "private_ip": "192.168.0.176",
            "spec_code": "geminidb.cassandra.xlarge.4",
            "status": "normal",
            "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
            "support_reduce": true
          }
        ],
        "status": "creating",
        "volume": {
          "size": 10,
          "used": 0.33
        }
      },
      "id": "8436a91546294036b75931e879882200in06",
      "lb_ip_address": "192.168.11.145",
      "lb_port": "8635",
      "maintenance_window": "02:00-06:00",
      "mode": "Cluster",
      "name": "nosql-efa6",
      "pay_mode": 0,
      "port": "8635",
      "region": "aaa",
      "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
      "ssl": 1,
      "status": "normal",
      "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
      "time_zone": "",
      "updated": "2019-01-17T07:05:47",
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
