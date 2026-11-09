# CreateInstance

创建文档数据库实例，包括集群实例、副本集实例、以及单节点实例。

- 云服务：DDS（DDS）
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
    required    string    body    可用区ID。非专属云用户可以选择多个AZ，创建跨AZ的集群。专属云用户暂不支持创建跨AZ的集群。取值：非空，请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
  --datastore.storage_engine
    required    string    body    存储引擎。支持WiredTiger存储引擎。取值为“wiredTiger”。
  --datastore.type
    required    string    body    数据库版本类型。取值“DDS-Community”。
  --datastore.version
    required    string    body    数据库版本。支持3.4及以上版本。取值为“3.4”、“4.0”、“4.2”、“4.4”、“5.0”。
  --flavor.[N].num
    required    string    body    节点数量。
    取值：
      - 集群实例下“mongos”类型的节点数量可取2~16。
      - 集群实例下“shard”类型的组数量可取2~16。
      - “shard”类型的组数量可取2~16。
      - “config”类型的组数量只能取1。
      - “replica”类型的组数量可取3，5，7。
      - “single”类型的节点数量只能取1。
  --flavor.[N].spec_code
    required    string    body    资源规格编码
  --flavor.[N].type
    required    string    body    节点类型。
    取值：
      - 集群实例包含mongos、shard和config节点，各节点下该参数取值分别为“mongos”、“shard”和“config”。
      - 副本集实例下该参数取值为“replica”。
      - 单节点实例下该参数取值为“single”。
  --mode
    required    string    body    实例类型。支持集群、副本集、以及单节点。
    取值
      - Sharding
      - ReplicaSet
      - Single
  --name
    required    string    body    实例名称。用于表示实例的名称，用于表示实例的名称，允许和已有名称重复。
    取值范围：长度为4~64位，必须以字母开头（A~Z或a~z），区分大小写，可以包含字母、数字（0~9）、中划线（-）或者下划线（_），不能包含其他特殊字符。
  --region
    required    string    body    - 区域ID
    - 取值：非空。
  --security_group_id
    required    string    body    指定实例所属的安全组ID。
    获取方法请参见《虚拟私有云API参考》中“安全组”的内容。
  --subnet_id
    required    string    body    子网ID。获取方法请参见《虚拟私有云API参考》中“子网”的内容。
  --vpc_id
    required    string    body    虚拟私有云ID。获取方法请参见《虚拟私有云API参考》中“VPC”的内容。
    取值：非空，字符长度校验，严格UUID正则校验。
  --backup_strategy.keep_days
    optional    string    body    指定已生成的备份文件可以保存的天数。
    取值范围：0～732。
      - 取0值，表示不设置自动备份策略。
      - 不传该参数，默认开启自动备份策略，备份文件默认保存7天。
  --backup_strategy.start_time
    optional    string    body    备份时间段。自动备份将在该时间段内触发。
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
      - HH取值必须比hh大1。
      - mm和MM取值必须相同，且取值必须为00、15、30或45。
  --charge_info.charge_mode
    optional    string    body    计费模式。
    取值范围：
      - prePaid：预付费，即包年/包月。
      - postPaid：后付费，即按需付费。
  --charge_info.is_auto_pay
    optional    boolean    body    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    取值范围：
      - true，表示自动从账户中支付
      - false，表示手动从账户中支付，默认为该支付方式。
  --charge_info.is_auto_renew
    optional    boolean    body    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    取值范围：
      - true，表示自动续订。
      - false，表示不自动续订，默认为该方式。
  --charge_info.period_num
    optional    integer    body    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    取值范围：
      - 当“period_type”为“month”时，取值为1~9。
      - 当“period_type”为“year”时，取值为1~3
  --charge_info.period_type
    optional    string    body    订购周期类型。
    “charge_mode”为“prePaid”时生效，且为必选值。
    取值范围：
      - month：包月。
      - year：包年。
  --configurations.[N].configuration_id
    optional    string    body    参数组id。
  --configurations.[N].type
    optional    string    body    节点类型。
    取值：
      - 集群实例包含mongos、shard和config节点，各节点下该参数取值分别为“mongos”、“shard”和“config”。
      - 副本集实例下该参数取值为“replica”。
      - 单节点实例下该参数取值为“single”。
  --disk_encryption_id
    optional    string    body    磁盘加密时的密钥ID，严格UUID正则校验。
    不传该参数时，表示不进行磁盘加密。
  --dss_pool_id
    optional    string    body    Dec用户专属存储ID，默认为空。仅Dec用户支持该参数。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --flavor.[N].size
    optional    string    body    磁盘大小。
    取值：必须为10的整数倍。单位为GB。
      - 对于集群实例，shard组可取10GB~2000GB，config组仅可取20GB。mongos节点不涉及选择磁盘，该参数无意义。
      - 对于副本集实例，可取10GB~2000GB。
      - 对于单节点实例，可取10GB~1000GB。
  --flavor.[N].storage
    optional    string    body    磁盘类型。
    取值：ULTRAHIGH，表示SSD。
      - 对于集群实例的shard和config节点、副本集、以及单节点实例，该参数有效。mongos节点不涉及选择磁盘，该参数无意义。
  --password
    optional    string    body    数据库密码。
    取值范围：长度为8~32位，必须是大写字母（A~Z）、小写字母（a~z）、数字（0~9）、特殊字符~!@#%^*-_=+?的组合。
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --port
    optional    string    body    数据库访问端口。
    取值范围：2100~9500，以及27017、27018、27019。
    不传该参数时，创建实例的访问端口默认为8635。
  --server_group_policies.[N]
    optional    array<string>    body    创建新实例设置云服务器组关联的策略名称列表，仅专属云创建实例时有效。
    取值
       - 取“anti-affinity”，表示DDS实例开启反亲和部署，反亲和部署是出于高可用性考虑，将您的Primary、Secondary和Hidden节点分别创建在不同的物理机上。当前仅支持该值，不传该值默认不开启反亲和部署。
  --ssl_option
    optional    string    body    SSL开关选项。
    取值：
    - 取“0”，表示DDS实例默认不启用SSL连接。
    - 取“1”，表示DDS实例默认启用SSL连接。
    - 不传该参数时，默认启用SSL连接。
  --tags.[N].key
    optional    string    body    标签键。最大长度36个unicode字符。
    
    key不能为空，不能为空字符串，不能重复。字符集：A-Z，a-z ，
    0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    optional    string    body    标签值。最大长度43个unicode字符。
    可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDS CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az1",
    "backup_strategy": {
      "keep_days": "string",
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": false,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "configurations": [
      {
        "configuration_id": "string",
        "type": "mongos"
      }
    ],
    "datastore": {
      "storage_engine": "wiredTiger",
      "type": "DDS-Community",
      "version": "string"
    },
    "disk_encryption_id": "string",
    "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
    "enterprise_project_id": "string",
    "flavor": [
      {
        "num": "string",
        "size": "string",
        "spec_code": "string",
        "storage": "string",
        "type": "mongos"
      }
    ],
    "mode": "string",
    "name": "string",
    "password": "string",
    "port": "string",
    "region": "string",
    "security_group_id": "string",
    "server_group_policies": [
      {}
    ],
    "ssl_option": "string",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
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
hcloud DDS CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    实例ID。
  datastore.type
    string    数据库版本类型。取值“DDS-Community”。
  datastore.version
    string    数据库版本。支持3.4及以上版本。取值为“3.4”、“4.0”、“4.2”、“4.4”、“5.0”。
  datastore.storage_engine
    string    存储引擎。支持WiredTiger存储引擎。取值为“wiredTiger”。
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
  port
    integer    数据库访问端口。
  disk_encryption_id
    string    磁盘加密的密钥ID，与请求参数相同。
  mode
    string    实例类型，与请求参数相同。
  configurations.[N].type
    string    节点类型。
    取值：
      - 集群实例包含mongos、shard和config节点，各节点下该参数取值分别为“mongos”、“shard”和“config”。
      - 副本集实例下该参数取值为“replica”。
      - 单节点实例下该参数取值为“single”。
  configurations.[N].configuration_id
    string    参数组id。
  flavor.[N].type
    string    节点类型。
    取值：
      - 集群实例包含mongos、shard和config节点，各节点下该参数取值分别为“mongos”、“shard”和“config”。
      - 副本集实例下该参数取值为“replica”。
      - 单节点实例下该参数取值为“single”。
  flavor.[N].num
    string    节点数量。
    取值：
      - 集群实例下“mongos”类型的节点数量可取2~16。
      - 集群实例下“shard”类型的组数量可取2~16。
      - “shard”类型的组数量可取2~16。
      - “config”类型的组数量只能取1。
      - “replica”类型的组数量可取3，5，7。
      - “single”类型的节点数量只能取1。
  flavor.[N].storage
    string    磁盘类型。
    取值：ULTRAHIGH，表示SSD。
      - 对于集群实例的shard和config节点、副本集、以及单节点实例，该参数有效。mongos节点不涉及选择磁盘，该参数无意义。
  flavor.[N].size
    string    磁盘大小。
    取值：必须为10的整数倍。单位为GB。
      - 对于集群实例，shard组可取10GB~2000GB，config组仅可取20GB。mongos节点不涉及选择磁盘，该参数无意义。
      - 对于副本集实例，可取10GB~2000GB。
      - 对于单节点实例，可取10GB~1000GB。
  flavor.[N].spec_code
    string    资源规格编码
  backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
      - HH取值必须比hh大1。
      - mm和MM取值必须相同，且取值必须为00、15、30或45。
  backup_strategy.keep_days
    string    指定已生成的备份文件可以保存的天数。
    取值范围：0～732。
      - 取0值，表示不设置自动备份策略。
      - 不传该参数，默认开启自动备份策略，备份文件默认保存7天。
  enterprise_project_id
    string    企业项目ID。取值为“0”，表示为default企业项目。
  ssl_option
    string    SSL开关选项，与请求参数相同。
  dss_pool_id
    string    专属存储池ID。
  job_id
    string    创建实例的工作流ID。
  tags.[N].key
    string    标签键。最大长度36个unicode字符。
    
    key不能为空，不能为空字符串，不能重复。字符集：A-Z，a-z ，
    0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  tags.[N].value
    string    标签值。最大长度43个unicode字符。
    可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  order_id
    string    创建实例的订单ID，仅创建包年包月实例时返回该参数。
  charge_info.charge_mode
    string    计费模式。
    取值范围：
      - prePaid：预付费，即包年/包月。
      - postPaid：后付费，即按需付费。
  charge_info.period_type
    string    订购周期类型。
    “charge_mode”为“prePaid”时生效，且为必选值。
    取值范围：
      - month：包月。
      - year：包年。
  charge_info.period_num
    integer    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    取值范围：
      - 当“period_type”为“month”时，取值为1~9。
      - 当“period_type”为“year”时，取值为1~3
  charge_info.is_auto_renew
    boolean    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    取值范围：
      - true，表示自动续订。
      - false，表示不自动续订，默认为该方式。
  charge_info.is_auto_pay
    boolean    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    取值范围：
      - true，表示自动从账户中支付
      - false，表示手动从账户中支付，默认为该支付方式。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "availability_zone": "az1xahz",
  "backup_strategy": {
    "keep_days": "8",
    "start_time": "08:15-09:15"
  },
  "configurations": [
    {
      "configuration_id": "acb288dbd1174f26a8960b45591bd98apr02",
      "type": "mongos"
    },
    {
      "configuration_id": "5bca546f0be64b038124ef9cedd1bfa1pr02",
      "type": "shard"
    },
    {
      "configuration_id": "4d123b3ba8294921802b11bf4d8c5735pr02",
      "type": "config"
    }
  ],
  "created": "2019-01-16 09:34:36",
  "datastore": {
    "storage_engine": "wiredTiger",
    "type": "DDS-Community",
    "version": "3.2"
  },
  "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
  "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4dd",
  "enterprise_project_id": "",
  "flavor": [
    {
      "num": 2,
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos"
    },
    {
      "num": 2,
      "size": 20,
      "spec_code": "dds.mongodb.c6.medium.4.shard",
      "type": "shard"
    },
    {
      "num": 1,
      "size": 20,
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config"
    }
  ],
  "id": "39b6a1a278844ac48119d86512e0000bin02",
  "job_id": "c010abd0-48cf-4fa8-8cbc-090f093eaa2f",
  "mode": "Sharding",
  "name": "test-cluster-01",
  "region": "cn-xianhz-1",
  "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "ssl_option": "1",
  "status": "creating",
  "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "tags": [
    {
      "key": "dds001",
      "value": "dds001"
    }
  ],
  "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
