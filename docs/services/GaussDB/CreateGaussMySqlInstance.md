# CreateGaussMySqlInstance

创建云数据库TaurusDB实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --availability_zone_mode
    required    string    body    可用区类型,单可用区single或多可用区multi。
  --backup_strategy.start_time
    required    string    body    自动备份开始时间段。自动备份将在该时间一个小时内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    1. HH取值必须比hh大1。
    2. mm和MM取值必须相同，且取值必须为00。
  --charge_info.charge_mode
    required    string    body    计费模式。
    
    取值范围：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  --datastore.type
    required    string    body    数据库引擎，现在只支持gaussdb-mysql。
  --datastore.version
    required    string    body    兼容的三位开源数据库版本号。
    
    获取方法请参见[查询数据库引擎的版本](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlEngineVersion.html)返回的version字段。
  --flavor_ref
    required    string    body    规格码。
  --mode
    required    string    body    **参数解释**：  
    
    实例模式。
    
    **约束限制**： 
    
    不涉及。
    
    **取值范围**：
    
    - Cluster：集群版。
    - StandSingle：单机版。
    
    **默认取值**：
    
    不涉及。
  --name
    required    string    body    实例名称。用于表示实例的名称，同一租户下，同类型的实例名可重名。
    
    取值范围：最小为4个字符，最大为64个字符且不超过64个字节（注意：一个中文字符占用3个字节），必须以字母或中文开头，区分大小写，可以包含字母、数字、中划线、下划线或中文，不能包含其他特殊字符。
  --password
    required    string    body    数据库密码。
    
    取值范围：至少包含以下字符的三种：大小写字母、数字和特殊符号~!@#$%^*-_=+?,()&，长度8~32个字符。
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。如果您输入弱密码，系统会自动判定密码非法。
  --region
    required    string    body    区域ID。
  --slave_count
    required    integer    body    只读节点个数。单次接口调用最多支持创建9个只读节点。实例模式取值为StandSingle时取值必须为0。
  --subnet_id
    required    string    body    子网的网络ID。
  --vpc_id
    required    string    body    虚拟私有云ID。
  --backup_strategy.keep_days
    optional    string    body    自动备份保留天数，取值范围：1-732
  --charge_info.is_auto_pay
    optional    string    body    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付，默认该方式。
    - false，为手动支付。
  --charge_info.is_auto_renew
    optional    string    body    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    - true，为自动续订。
    - false，为不自动续订，默认该方式。
  --charge_info.period_num
    optional    integer    body    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
  --charge_info.period_type
    optional    string    body    订购周期类型。
    
    取值范围：
    
    - month：包月。
    - year：包年。
    
    说明：“charge_mode”为“prePaid”时生效，且为必选值。
  --configuration_id
    optional    string    body    参数模板ID。
  --datastore.kernel_version
    optional    string    body    内核数据库版本。如果需要指定具体的内核版本，请联系客服人员添加白名单。
    
    完整的四位内核数据库版本，获取方法请参见[查询数据库引擎的版本](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlEngineVersion.html)返回的kernel_version字段。
  --dedicated_resource_id
    optional    string    body    专属资源池ID，只有开通专属资源池后才可以下发此参数。
  --enable_binlog
    optional    boolean    body    **参数解释**：
    
    是否打开本地Binlog日志。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true: 打开。
    - false: 关闭。
    
    **默认取值**：
    
    false。
  --enterprise_project_id
    optional    string    body    企业项目ID。如果账户开通企业项目服务则该参数必选，未开启该参数不可选。
  --lower_case_table_names
    optional    integer    body    表名大小写是否敏感，默认值是“1”。
    
    取值范围：
    - 0：表名被存储成固定且表名称大小写敏感。
    - 1：表名将被存储成小写且表名称大小写不敏感。
  --master_availability_zone
    optional    string    body    主可用区。
  --restore_point.backup_id
    optional    string    body    备份文件ID。
  --restore_point.restore_time
    optional    integer    body    PITR。要恢复的时间点。
  --restore_point.source_instance_id
    optional    string    body    源实例ID。
  --restore_point.type
    optional    string    body    备份类型。当参数为空时，backup_id不能为空，即默认按备份文件恢复。
    当参数不为空时，取值范围：
    - backup：表示按备份文件恢复；
    - timestamp：表示按时间点恢复；
  --security_group_id
    optional    string    body    安全组ID。如果实例所选用的子网开启网络ACL进行访问控制，则该参数非必选。如果未开启ACL进行访问控制，则该参数必选。
  --tags.[N].key
    optional    string    body    标签键。最大长度36个unicode字符。key不能为空或者空字符串，不能为空格。
    
    字符集：A-Z，a-z ，0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    optional    string    body    标签值。最大长度43个unicode字符。可以为空字符串。
    
    字符集：A-Z，a-z ，0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tde_info.enable_tde
    optional    boolean    body    是否打开透明加密功能。
  --tde_info.encryption_type
    optional    string    body    透明加密算法，支持AES256、SM4加密算法。
  --time_zone
    optional    string    body    时区。默认时区为UTC。
  --volume.size
    optional    string    body    **参数解释**：
    
    磁盘大小，单位GB。
    
    **约束限制**：
    
    必须为10的整数倍。创建按需实例时不可选。
    
    **取值范围**：
    
    10-128000。
    
    **默认取值**：
    
    10。
  --volume.type
    optional    string    body    **参数解释**：
    
    磁盘存储类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - DL6：DL6存储类型。
    - DL5：DL5存储类型。
    
    **默认取值**：
    
    DL6。
  --volume_auto_expand.limit_size
    optional    integer    body    **参数解释**：
    
    存储自动扩容上限，需要为10的倍数，单位GB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    10-128000。
    
    **默认取值**：
    
    不涉及。
  --volume_auto_expand.step_percent
    optional    integer    body    **参数解释**：
    
    扩容步长百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    5-50。
    
    **默认取值**：
    
    不涉及。
  --volume_auto_expand.trigger_available_percent
    optional    integer    body    **参数解释**：
    
    可用存储空间率。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 1
    - 5
    - 10
    - 15
    - 20
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateGaussMySqlInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone_mode": "value",
    "backup_strategy": {
      "keep_days": "value",
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": "value",
      "is_auto_renew": "value",
      "period_num": 1,
      "period_type": "value"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "datastore": {
      "kernel_version": "value",
      "type": "value",
      "version": "value"
    },
    "dedicated_resource_id": "value",
    "enable_binlog": true,
    "enterprise_project_id": "value",
    "flavor_ref": "rds.mysql.s1.large",
    "lower_case_table_names": 1,
    "master_availability_zone": "value",
    "mode": "value",
    "name": "value",
    "password": "value",
    "region": "value",
    "restore_point": {
      "backup_id": "value",
      "restore_time": 1,
      "source_instance_id": "value",
      "type": "value"
    },
    "security_group_id": "value",
    "slave_count": 1,
    "subnet_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tde_info": {
      "enable_tde": true,
      "encryption_type": "value"
    },
    "time_zone": "value",
    "volume": {
      "size": "value",
      "type": "value"
    },
    "volume_auto_expand": {
      "limit_size": 1,
      "step_percent": 1,
      "trigger_available_percent": 1
    },
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateGaussMySqlInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  instance
    string    实例信息
  instance.availability_zone_mode
    string    可用区模式，与请求参数相同。
  instance.backup_strategy
    string    -
  instance.backup_strategy.keep_days
    string    自动备份保留天数，取值范围：1-732
  instance.backup_strategy.start_time
    string    自动备份开始时间段。自动备份将在该时间一个小时内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    1. HH取值必须比hh大1。
    2. mm和MM取值必须相同，且取值必须为00。
  instance.charge_info
    string    -
  instance.charge_info.charge_mode
    string    计费模式。
    
    取值范围：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  instance.charge_info.is_auto_pay
    string    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付，默认该方式。
    - false，为手动支付。
  instance.charge_info.is_auto_renew
    string    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    - true，为自动续订。
    - false，为不自动续订，默认该方式。
  instance.charge_info.period_num
    integer    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
  instance.charge_info.period_type
    string    订购周期类型。
    
    取值范围：
    
    - month：包月。
    - year：包年。
    
    说明：“charge_mode”为“prePaid”时生效，且为必选值。
  instance.configuration_id
    string    参数组ID。
  instance.datastore
    string    -
  instance.datastore.kernel_version
    string    内核数据库版本。
    
    完整的四位内核数据库版本号，获取方法请参见[查询数据库引擎的版本](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlEngineVersion.html)返回的kernel_version字段。
  instance.datastore.type
    string    数据库引擎，现在只支持gaussdb-mysql。
  instance.datastore.version
    string    兼容的三位开源数据库版本号。
    
    获取方法请参见[查询数据库引擎的版本](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlEngineVersion.html)返回的version字段。
  instance.enterprise_project_id
    string    企业项目ID。
  instance.flavor_ref
    string    规格码，与请求参数相同。
  instance.id
    string    实例ID。
  instance.master_availability_zone
    string    主可用区ID。
  instance.mode
    string    实例类型，仅支持Cluster。
  instance.name
    string    实例名称。用于表示实例的名称，同一租户下，同类型的实例名称可相同。
    
    取值范围：4~64个字符之间，必须以字母开头，不区分大小写，可以包含字母、数字、中划线或者下划线,
    不能包含其它的特殊字符。
  instance.port
    string    数据库端口信息。
  instance.region
    string    区域ID，与请求参数相同。
  instance.security_group_id
    string    安全组ID，与请求参数相同。
  instance.status
    string    实例状态。
  instance.subnet_id
    string    子网ID，与请求参数相同。
  instance.volume
    string    volume信息。创建包年/包月实例有返回。
  instance.volume.size
    integer    磁盘大小。单位GB。
    
    取值范围：10~128000，为10的整数倍。
  instance.vpc_id
    string    虚拟私有云ID，与请求参数相同。
  job_id
    string    实例创建的任务ID。
    
    仅创建按需实例时会返回该参数。
  order_id
    string    订单号，创建包年包月时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "instance": {
    "availability_zone_mode": "string",
    "backup_strategy": {
      "keep_days": "string",
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": "string",
      "is_auto_renew": "string",
      "period_num": 0,
      "period_type": "month"
    },
    "configuration_id": "string",
    "datastore": {
      "kernel_version": "string",
      "type": "string",
      "version": "string"
    },
    "enterprise_project_id": "string",
    "flavor_ref": "string",
    "id": "string",
    "master_availability_zone": "string",
    "mode": "string",
    "name": "string",
    "port": "string",
    "region": "string",
    "security_group_id": "string",
    "status": "string",
    "subnet_id": "string",
    "volume": {
      "size": 0
    },
    "vpc_id": "string"
  },
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d",
  "order_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
