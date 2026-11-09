# CreateInstance

创建数据库实例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    **参数解释：**
    可用区ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    取值：请参见查询所有实例规格信息中返回的“az_status” ，支持创建3可用区实例，中间以逗号隔开。
    **默认取值：**
    不涉及。
  --datastore.storage_engine
    required    string    body    **参数解释：**
    存储引擎。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GeminiDB Cassandra实例支持RocksDB存储引擎，取值为“rocksDB”。
    - GeminiDB Mongo实例支持RocksDB存储引擎，取值为“rocksDB”。
    - GeminiDB Influx实例支持RocksDB存储引擎，取值为“rocksDB”。
    - GeminiDB Redis实例支持RocksDB存储引擎，取值为“rocksDB”。
    **默认取值：**
    不涉及。
  --datastore.type
    required    string    body    **参数解释：**
    数据库类型。
    **约束限制：**
    支持GeminiDB Cassandra、GeminiDB Mongo、GeminiDB Influx和GeminiDB Redis数据库实例。
    **取值范围：**
    - 取值为“cassandra”，表示创建GeminiDB Cassandra数据库实例。
    - 取值为“mongodb”，表示创建GeminiDB Mongo数据库实例。
    - 取值为“influxdb”，表示创建GeminiDB Influx数据库实例。
    - 取值为“redis”，表示创建GeminiDB Redis数据库实例。
    - 取值为“dynamodb”，表示创建GeminiDB兼容DynamoDB数据库实例。
    - 取值为“hbase”，表示创建GeminiDB HBase数据库实例。
    **默认取值：**
    不涉及。
  --datastore.version
    required    string    body    **参数解释：**
    数据库版本。
    **约束限制：**
    - GeminiDB Cassandra实例支持3.11版本，取值为“3.11”。
    - GeminiDB Mongo实例支持4.0版本，取值为4.0"。
    - GeminiDB Influ经典部署模式集群类型实例支持1.8版本，取值为“1.8”。
    - GeminiDB Influx云原生部署模式集群类型实例支持1.7版本，取值为“1.7”。
    - GeminiDB Redis实例支持5.0版本，取值为“5.0”。
    - GeminiDB DynamoDB实例取值为“”。
    - GeminiDB HBase实例取值为“”。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --flavor.[N].num
    required    string    body    **参数解释：**
    节点数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GeminiDB Cassandra实例的节点数量可取3~60。
    - GeminiDB Mongo 4.0版本副本集实例的节点数量为3。
    - GeminiDB Influx集群实例的节点数量可取3~16。
    - GeminiDB Influx单节点实例的节点数量可取1。
    - GeminiDB Redis实例的节点数量可取3~12。
    **默认取值：**
    不涉及。
  --flavor.[N].size
    required    string    body    **参数解释：**
    磁盘大小。必须为整数，单位为GB。
    **约束限制：**
    GeminiDB Cassandra，GeminiDB Mongo，GeminiDB Influx的最小磁盘容量100GB，最大磁盘容量与实例的性能规格有关。GeminiDB Redis的最大和最小磁盘容量与节点数和实例的性能规格有关。
    **取值范围：**
    - GeminiDB Cassandra请参见数据库实例规格。
    - GeminiDB Mongo请参见数据库实例规格。
    - GeminiDB Influx请参见数据库实例规格。
    - GeminiDB Redis请参见数据库实例规格。
    **默认取值：**
    不涉及。
  --flavor.[N].spec_code
    required    string    body    -| **参数解释：** 资源规格编码。 **约束限制：** 不涉及。 **取值范围：** 获取方法请参见查询数据库规格 - QueryingInstanceSpecifications中响应参数“spec_code”的值。 **默认取值：** 不涉及。
  --flavor.[N].storage
    required    string    body    **参数解释：**
    磁盘类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    取值为“ULTRAHIGH”，表示SSD盘。
    **默认取值：**
    不涉及。
  --mode
    required    string    body    **参数解释：**
    实例类型。
    **约束限制：**
    不涉及。
    **取值范围：**
      -  GeminiDB Cassandra支持经典部署模式集群类型，取值为“Cluster”。
      -  GeminiDB Cassandra支持云原生部署模式集群类型，取值“CloudNativeCluster”。
      -  GeminiDB Mongo4.0版本支持副本集类型，取值为“ReplicaSet”。
      -  GeminiDB Influx支持经典部署模式集群类型，取值为“Cluster”。
      -  GeminiDB Influx支持云原生部署模式集群增强类型，取值为“CloudNativeCluster”。
      -  GeminiDB Influx支持经典部署模式单节点类型，取值为“InfluxdbSingle”。
      -  GeminiDB Influx支持经典部署模式集群增强类型，取值为“EnhancedCluster”。
      -  GeminiDB Redis支持经典部署模式Proxy集群类型，取值为“Cluster”。
      -  GeminiDB redis支持云原生部署模式集群类型，取值为“CloudNativeCluster”。
      -  GeminiDB Redis支持经典部署模式Cluster集群类型，取值为“RedisCluster”
      -  GeminiDB Redis支持经典部署模式主备类型，取值为“Replication”。
      -  GeminiDB兼容DynamoDB支持经典部署模式集群类型，取值为“Cluster”。
      -  GeminiDB兼容DynamoDB支持云原生部署模式集群类型，取值“CloudNativeCluster”。
      -  GeminiDB HBase支持经典部署模式集群类型，取值为“Cluster”。
      -  GeminiDB HBase支持云原生部署模式集群类型，取值“CloudNativeCluster”。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    实例名称，允许和已有名称重复。
    **约束限制：**
    区分大小写，可以包含字母、数字（0~9）、中划线（-）或者下划线（_），不能包含其他特殊字符。
    **取值范围：**
    长度为4~64位，必须以字母开头（A~Z或a~z）。
    **默认取值：**
    不涉及。
  --password
    required    string    body    **参数解释：**
    数据库密码。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为8~32位，必须是大写字母（A~Z）、小写字母（a~z）、数字（0~9）、特殊字符~!@#%^*-_=+?的组合。建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
    **默认取值：**
    不涉及。
  --region
    required    string    body    **参数解释：**
    区域ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    非空。
  --security_group_id
    required    string    body    **参数解释：**
    安全组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
     获取方法如下：
      - 方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
    **默认取值：**
    不涉及。
  --subnet_id
    required    string    body    **参数解释：**
    子网的网络ID。
    **约束限制：**
    不涉及。
    **取值范围：**
     获取方法如下：
      - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
    **默认取值：**
    不涉及。
  --vpc_id
    required    string    body    **参数解释：**
    虚拟私有云ID。
    **约束限制：**
     获取方法如下：
      - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --availability_zone_detail.primary_availability_zone
    optional    string    body    **参数解释：**
    主可用区，应为单可用区且和备可用区不同。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --availability_zone_detail.secondary_availability_zone
    optional    string    body    **参数解释：**
    备可用区，应为单可用区且和主可用区不同。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --backup_strategy.keep_days
    optional    integer    body    **参数解释：**
    指定已生成的备份文件可以保存的天数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~35。
    - 取0值，表示不设置自动备份策略。
    - 不传该参数，默认开启自动备份策略，备份文件默认保存7天。
    **默认取值：**
    7。
  --backup_strategy.start_time
    optional    string    body    **参数解释：**
    备份时间段。自动备份将在该时间段内触发。
    **约束限制：**
    非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    - HH取值必须比hh大1。
    - mm和MM取值必须相同，且取值必须为00、15、30或45。
    - 不传该参数，默认的备份时间段为00:00-01:00。
    - 取值示例：23:00-00:00。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认的备份时间段为00:00-01:00。
  --charge_info.charge_mode
    optional    string    body    **参数解释：**
    计费模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
    **默认取值：**
    不涉及。
  --charge_info.is_auto_pay
    optional    string    body    **参数解释：**
    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，表示自动从账户中支付
    - false，表示手动从账户中支付，默认为该支付方式
    **默认取值：**
    false。
  --charge_info.is_auto_renew
    optional    string    body    **参数解释：**
    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，表示自动续订。
    - false，表示不自动续订，默认为该方式。
    **默认取值：**
    false。
  --charge_info.period_num
    optional    string    body    **参数解释：**
    指定订购的时间。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围：**
    - 当“period_type”为“month”时，取值为1~9。
    - 当“period_type”为“year”时，取值为1~3
    **默认取值：**
    不涉及。
  --charge_info.period_type
    optional    string    body    **参数解释：**
    订购周期类型。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围：**
    - month：包月。
    - year：包年。
    **默认取值：**
    不涉及。
  --configuration_id
    optional    string    body    **参数解释：**
    '参数模板ID。'
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --dedicated_resource_id
    optional    string    body    **参数解释：**
    '专属资源ID。'
    **约束限制：**
    只有开通专属资源池后才可以下发此参数。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --disk_encryption_id
    optional    string    body    **参数解释：**
    磁盘加密时的密钥ID，创建实例时不传该参数，表示不进行磁盘加密。
    **约束限制：**
    备份恢复新实例时不支持指定该参数，如果原实例使用了磁盘加密，新实例复用原实例加密的密钥ID。
    该参数仅GeminiDB influx 云原生部署模式集群增强版实例类型、GeminiDB Cassandra经典部署模式实例类型、GeminiDB兼容DynamoDB实例类型支持。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --dr_info.source_instance_id
    optional    string    body    **参数解释：**
    容灾源实例ID。可以调用查询实例列表和详情-QueryingInstancesandDetails接口获取。
    **约束限制：**
    - 创建容灾实例时该参数必传，表示为该源实例创建容灾实例。
    - 源实例为GeminiDB Cassandra实例。
    - 源实例状态为正常。
    - 传该参数时，Datastore的type参数的值必须为“cassandra”。
    - 一个源实例只能有一个容灾实例。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释：**
    '企业项目ID。'
    **约束限制：**
      -对于未开通企业多项目服务的用户，不传该参数。
      -对于已开通企业多项目服务的用户，不传该参数时，表示为default企业项目。获取方式请参见《企业管理API参考》的“查询企业项目列表”响应消息表“enterprise_project字段数据结构说明”的“id”。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --lb_access_control_settings.enabled
    optional    boolean    body    **参数解释：**
    是否开启负载均衡访问控制。
    **约束限制：**
    不涉及。
    **取值范围：**
     -true。
     -false。
    **默认取值：**
    不涉及。
  --lb_access_control_settings.ip_groups.[N].description
    optional    string    body    **参数解释：**
    备注信息。
    **约束限制：**
    最长255字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --lb_access_control_settings.ip_groups.[N].ip
    optional    string    body    **参数解释：**
    IP地址或网段。
    **约束限制：**
    支持IPv4。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --lb_access_control_settings.type
    optional    string    body    **参数解释：**
    黑白名单类型。
    **约束限制：**
    仅支持设置黑名单或白名单中的一种，当配置切换时，原配置会失效。
    **取值范围：**
     -blackList黑名单
     -whiteList白名单。
    **默认取值：**
    不涉及。
  --port
    optional    string    body    **参数解释：**
    数据库访问端口号。
    **约束限制：**
    目前仅支持GeminiDB
    Redis实例支持自定义端口，取值范围为：1024~65535，禁用端口号为：2180、2887、3887、6377、6378、6380、8018、8079、8091、8479、8484、8999、12017、12333、50069。
    
    不指定端口时，创建GeminiDB Redis实例的访问端口默认为6379。
    
    如果该实例计划用于搭建双活容灾场景，请配置为8635端口。
    **取值范围：**
    取值范围为：1024~65535，禁用端口号为：2180、2887、3887、6377、6378、6380、8018、8079、8091、8479、8484、8999、12017、12333、50069。
    **默认取值：**
    6379。
  --product_type
    optional    string    body    **参数解释：**
    产品类型。
    **约束限制：**
    当创建GeminiDB Redis云原生部署模式集群类型必传此参数。
    **取值范围：**
    - Capacity 容量型
    **默认取值：**
    不涉及。
  --restore_info.backup_id
    optional    string    body    **参数解释：**
    全量备份文件ID。
    **约束限制：**
    用于根据指定备份恢复数据到一个新创建的实例的场景，此场景下该字段取值不能为空。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --restore_info.restore_time
    optional    integer    body    **参数解释：**
    数据恢复的指定的时间点。
    **约束限制：**
    用于恢复指定实例的指定时间点的数据到一个新创建的实例的场景，此场景下该字段取值不能为空。
    **取值范围：**
    取值为UTC 13位毫秒数，可通过查询实例可恢复的时间段 - QueryingtheTimeWindowWhenaBackupCanBeRestored接口进行查询。
    **默认取值：**
    不涉及。
  --restore_info.source_instance_id
    optional    string    body    **参数解释：**
    数据恢复参考的指定实例的ID。
    **约束限制：**
    用于恢复指定实例的指定时间点的数据到一个新创建的实例的场景，此场景下该字段取值不能为空。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ssl_option
    optional    string    body    **参数解释：**
    SSL开关选项。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 取“0”，表示DDS实例默认不启用SSL连接。
    - 取“1”，表示DDS实例默认启用SSL连接。
    - 不传该参数时，默认不启用SSL连接。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az1",
    "availability_zone_detail": {
      "primary_availability_zone": "string",
      "secondary_availability_zone": "string"
    },
    "backup_strategy": {
      "keep_days": 0,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": false,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "configuration_id": "string",
    "datastore": {
      "storage_engine": "string",
      "type": "string",
      "version": "string"
    },
    "dedicated_resource_id": "string",
    "disk_encryption_id": "string",
    "dr_info": {
      "source_instance_id": "string"
    },
    "enterprise_project_id": "string",
    "flavor": [
      {
        "num": "string",
        "size": "string",
        "spec_code": "string",
        "storage": "string"
      }
    ],
    "lb_access_control_settings": {
      "enabled": true,
      "ip_groups": [
        {
          "description": "some description",
          "ip": "123.123.123.0/24"
        }
      ],
      "type": "blackList"
    },
    "mode": "string",
    "name": "string",
    "password": "string",
    "port": "string",
    "product_type": "string",
    "region": "string",
    "restore_info": {
      "backup_id": "string",
      "restore_time": 0,
      "source_instance_id": "string"
    },
    "security_group_id": "string",
    "ssl_option": "string",
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    实例ID。
  datastore.type
    string    数据库类型。
    - 支持GeminiDB Cassandra，GeminiDB Mongo，GeminiDB Influx数据库实例。
    - 取值为“cassandra”，表示创建GeminiDB Cassandra数据库实例。
    - 取值为“mongodb”，表示创建GeminiDB Mongo数据库实例。
    - 取值为“influxdb”，表示创建GeminiDB Influx数据库实例。
    - 取值为“dynamodb”，表示创建GeminiDB DynamoDB数据库实例。
    - 取值为“hbase”，表示创建GeminiDB Hbase数据库实例。
  datastore.version
    string    数据库版本。
    - GeminiDB Cassandra实例支持3.11版本，取值为“3.11”。
    - GeminiDB Mongo实例支持3.4，4.0版本，取值为"3.4"或"4.0"。
    - GeminiDB Influx实例支持1.7版本，取值为“1.7”。
    - GeminiDB DynamoDB取值为“”。
    - GeminiDB HBase取值为“”。
  datastore.storage_engine
    string    存储引擎。
    - GeminiDB Cassandra实例支持RocksDB存储引擎，取值为“rocksDB”。
    - GeminiDB Mongo实例支持RocksDB存储引擎，取值为“rocksDB”。
    - GeminiDB Influx实例支持RocksDB存储引擎，取值为“rocksDB”。
  name
    string    实例名称，与请求参数相同。
  created
    string    创建时间为本地时间，格式为“yyyy-mm-dd hh:mm:ss”。
  status
    string    实例状态，取值为“creating”。
  region
    string    区域ID，与请求参数相同。
  availability_zone
    string    可用区ID，与请求参数相同。
  vpc_id
    string    虚拟私有云ID，与请求参数相同。
  subnet_id
    string    子网ID，与请求参数相同。
  security_group_id
    string    实例所属的安全组ID，与请求参数相同。
  mode
    string    实例类型，与请求参数相同。
  flavor.[N].num
    string    节点数量。
      - GeminiDB Cassandra实例的节点数量可取3~12。
      - GeminiDB Mongo4.0版本副本集实例的节点数量可取3。
      - GeminiDB Influx实例的节点数量可取3~16。
  flavor.[N].storage
    string    磁盘类型。
    取值为“ULTRAHIGH”，表示SSD盘。
  flavor.[N].size
    string    磁盘大小。必须为10的整数倍。单位为GB。最小磁盘容量100GB，最大磁盘容量与实例的性能规格有关，详见数据库实例规格。
  flavor.[N].spec_code
    string    资源规格编码。获取方法请参见查询所有实例规格信息中响应参数“spec_code”的值。
  backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
      - HH取值必须比hh大1。
      - mm和MM取值必须相同，且取值必须为00、30。
      - 不传该参数，默认的备份时间段为00:00-01:00。
      - 取值示例：23:00-00:00。
  backup_strategy.keep_days
    string    指定已生成的备份文件可以保存的天数。
    取值范围：0~35。
      - 取0值，表示不设置自动备份策略。
      - 不传该参数，默认开启自动备份策略，备份文件默认保存7天。
  enterprise_project_id
    string    企业项目ID。取值为“0”，表示为default企业项目。
  dedicated_resource_id
    string    专属资源ID，只有创建在专属资源上的实例才会返回该字段。
  ssl_option
    string    SSL开关选项，与请求参数相同。
  job_id
    string    创建实例的任务ID, 仅创建按需实例时会返回该参数。
  order_id
    string    创建实例的订单ID，仅创建包年包月时返回该参数。
  charge_info.charge_mode
    string    计费模式。
    **取值范围：**
      - prePaid：预付费，即包年/包月。
      - postPaid：后付费，即按需付费。
  charge_info.period_type
    string    订购周期类型。
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围：**
      - month：包月。
      - year：包年。
  charge_info.period_num
    string    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    **取值范围：**
      - 当“period_type”为“month”时，取值为1~9。
      - 当“period_type”为“year”时，取值为1~3
  charge_info.is_auto_renew
    string    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **取值范围：**
      - true，表示自动续订。
      - false，表示不自动续订，默认为该方式。
  charge_info.is_auto_pay
    string    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    **取值范围：**
      - true，表示自动从账户中支付
      - false，表示手动从账户中支付，默认为该支付方式。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "availability_zone": "bbb",
  "backup_strategy": {
    "keep_days": "8",
    "start_time": "08:15-09:15"
  },
  "created": "2019-01-16 09:34:36",
  "datastore": {
    "storage_engine": "rocksDB",
    "type": "cassandra",
    "version": "3.11"
  },
  "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
  "enterprise_project_id": "0",
  "flavor": [
    {
      "num": 3,
      "size": 500,
      "spec_code": "geminidb.cassandra.4xlarge.4",
      "storage": "ULTRAHIGH"
    }
  ],
  "id": "39b6a1a278844ac48119d86512e0000bin06",
  "job_id": "c010abd0-48cf-4fa8-8cbc-090f093eaa2f",
  "mode": "Cluster",
  "name": "test-cassandra-01",
  "region": "aaa",
  "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "ssl_option": "1",
  "status": "creating",
  "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
