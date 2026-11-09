# CreateInstance

创建数据库实例。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 01 /v3/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    保证客户端请求幂等性的标识。 该标识为32位UUID格式，由客户端生成，且需确保72小时内不同请求之间该标识具有唯一性。
  --X-Language
    optional    string    header    语言
  --availability_zone
    required    string    body    可用区ID。对于数据库实例类型不是单机的实例，需要分别为实例所有节点指定可用区，并用逗号隔开。
    取值参见OpenAPI查询数据库规格(https://console.huaweicloud.com/apiexplorer/#/openapi/RDS/doc?api=ListFlavors)响应体的az_desc字段。
  --datastore.type
    required    string    body    数据库引擎，不区分大小写：
    - MySQL
    - PostgreSQL
    - SQLServer
    - MariaDB
  --datastore.version
    required    string    body    数据库版本。
    - MySQL引擎支持5.6、5.7、8.0版本。取值示例：5.7。具有相应权限的用户才可使用8.0，您可联系华为云客服人员申请。
    - PostgreSQL引擎支持9.5、9.6、10、11版本。取值示例：9.6。
    - Microsoft SQL Server：仅支持2017 企业版、2017 标准版、2017 web版、2014 标准版、2014 企业版、2016 标准版、2016 企业版、2012 企业版、2012 标准版、2012 web版、2008 R2 企业版、2008 R2 web版、2014 web版、2016 web版。取值示例2014_SE。 例如：2017标准版可填写2017_SE，2017企业版可填写2017_EE，2017web版可以填写2017_WEB
  --flavor_ref
    required    string    body    规格码,取值范围：非空。
    使用[查询数据库规格](https://support.huaweicloud.com/api-rds/rds_06_0002.html)接口响应消息中的 flavors字段中“spec_code”获取且对应az_status为“在售”状态。
  --name
    required    string    body    实例名称。
    用于表示实例的名称，同一租户下，同类型的实例名可重名。取值范围如下：
    - MySQL数据库支持的字符长度是4~64个字符，必须以字母开头，区分大小写，可以包含字母、数字、中文字符、中划线或者下划线，不能包含其他的特殊字符。
    - PostgreSQL和SQL Server数据库支持的字符长度是4~64个字符，必须以字母开头，区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
  --region
    required    string    body    区域ID。创建主实例时必选，其它场景不可选。
    取值参见OpenAPI查询数据库规格(https://console.huaweicloud.com/apiexplorer/#/openapi/RDS/doc?api=ListFlavors)响应体的az_desc字段。
  --security_group_id
    required    string    body    安全组ID。创建只读实例时不可选（只读实例的网络属性默认和主实例相同），其它场景必选。
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询安全组列表](https://support.huaweicloud.com/api-vpc/vpc_sg01_0003.html)。
  --subnet_id
    required    string    body    子网的网络ID信息。创建只读实例时不可选（只读实例的网络属性默认和主实例相同），其它场景必选。
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --volume.size
    required    integer    body    磁盘大小，单位为GB。
    取值范围：40GB~4000GB，必须为10的整数倍。
    
    部分用户支持40GB~6000GB，如果您想创建存储空间最大为6000GB的数据库实例，或提高扩容上限到10000GB，请联系客服开通。
    
    说明：对于只读实例，该参数无效，磁盘大小，默认和主实例相同。
  --volume.type
    required    string    body    磁盘类型。
    取值范围如下，区分大小写：
    - COMMON，表示SATA。
    - HIGH，表示SAS。
    - ULTRAHIGH，表示SSD。
    - ULTRAHIGHPRO，表示SSD尊享版，仅支持超高性能型尊享版（需申请权限）。
    - CLOUDSSD，表示SSD云盘，仅支持通用型和独享型规格实例。
    - LOCALSSD，表示本地SSD。
    - ESSD，表示极速型SSD，仅支持独享型规格实例。
  --vpc_id
    required    string    body    虚拟私有云ID。创建只读实例时不可选（只读实例的网络属性默认和主实例相同），其它场景必选。
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。
  --auto_enlarge_strategy.limitSize
    optional    integer    body    扩容上限，单位GB。“option”为true时，该参数必填。
  --auto_enlarge_strategy.option
    optional    boolean    body    是否开启自动扩容。
  --auto_enlarge_strategy.stepPercent
    optional    integer    body    每次自动扩容的步长，单位为百分比，即每次自动扩容当前存储空间的百分比。取值范围为5%~50%。
  --auto_enlarge_strategy.triggerAvailablePercent
    optional    integer    body    可用存储空间百分比，小于等于此值或者为10GB时触发扩容。“option”为true时，该参数必填。
  --backup_strategy.keep_days
    optional    integer    body    指定备份文件的可保存天数。
    
    取值范围：0～732。该参数缺省，或取值为0，表示关闭自动备份策略。如果需要延长保留时间请联系客服人员申请，自动备份最长可以保留2562天。
    
    说明：SQL Server的HA实例不支持关闭自动备份策略。
  --backup_strategy.start_time
    optional    string    body    备份时间段。自动备份将在该时间段内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    HH取值必须比hh大1。
    mm和MM取值必须相同，且取值必须为00、15、30或45。
  --charge_info.charge_mode
    optional    string    body    计费模式。
    
    取值范围：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  --charge_info.is_auto_pay
    optional    boolean    body    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付。
    - false，为手动支付，默认该方式。
  --charge_info.is_auto_renew
    optional    boolean    body    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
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
  --collation
    optional    string    body    仅限Microsoft SQL Server实例创建使用。对于MySQL和PostgreSQL实例，该参数无意义。取值范围：根据查询SQL Server可用字符集的字符集查询列表查询可设置的字符集。
    取值范围：根据[查询SQL Server可用字符集](https://support.huaweicloud.com/api-rds/rds_05_0010.html)查询可设置的字符集。
  --configuration_id
    optional    string    body    参数模板ID。可调用[获取参数模板列表](https://support.huaweicloud.com/api-rds/rds_09_0301.html)接口返回的ID获取。
  --count
    optional    integer    body    批量创建实例的数量，取值范围为1~50。
  --data_vip
    optional    string    body    指定实例的内网IP,目前仅支持设置IPv4地址。
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找子网的网段，选择未被占用的IP。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询私有IP列表](https://support.huaweicloud.com/api-vpc/vpc_privateip_0003.html),选择“device_owner”为空的私有IP。
  --datastore.complete_version
    optional    string    body    数据库完整版本号。仅在数据库引擎是”MySQL”和”PostgreSQL”时返回。
  --disk_encryption_id
    optional    string    body    用于磁盘加密的密钥ID，默认为空。
  --dry_run
    optional    boolean    body    是否只预检此次请求，仅支持MySQL。
    - true：发送参数检查请求，不会创建实例。
      - 检查通过：返回202状态码。
      - 检查不通过：返回对应错误码，详情请参考错误码。
    - false：发送正常请求，通过检查后，并且执行创建实例的请求。
  --dsspool_id
    optional    string    body    Dec用户专属存储ID，每个az配置的专属存储不同，Dec用户创建实例时，对于数据库实例类型不是单机或只读的实例，需要分别为实例所有节点指定dsspoolId，并用逗号隔开。
    获取方法如下：
    - 方法1：登录专属分布式存储服务DSS的控制台界面，查看专属存储列表，选择符合条件的az下的专属dss的ID。
    - 方法2：通过专属分布式存储服务DSS的API接口查询，具体操作可参考[获取专属存储详情列表](https://support.huaweicloud.com/api-dss/dss_02_1002.html)。
  --enterprise_project_id
    optional    string    body    企业项目ID。
    使用请参考《企业管理 API参考》的[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)响应消息表“enterprise_project字段数据结构说明”的“id”。
  --ha.mode
    optional    string    body    实例主备模式，取值：Ha（主备），不区分大小写。
  --ha.replication_mode
    optional    string    body    备机同步参数。实例主备模式为Ha时有效。
    取值：
    - MySQL为“async”或“semisync”。
    - PostgreSQL为“async”或“sync”。
    - Microsoft SQL Server为“sync”。
  --is_auto_upgrade
    optional    boolean    body    是否开启自动小版本升级，默认为false，仅支持PostgreSQL。
    - true：开启自动小版本升级。
    - false：不开启自动小版本升级。
  --password
    optional    string    body    数据库密码。创建只读实例时不可选，其它场景必选。
    
    取值范围：
    
    非空，由大小写字母、数字和特殊符号~!@#%^*-_=+?组成，长度8~32个字符。
    
    其中允许的特殊字符如下：
    - MySQL数据库允许输入~!@#$%^*-_=+?,特殊字符。
    - SQL Server数据库允许输入~!@#$%^*-_+?,特殊字符。
    - PostgreSQL数据库允许输入~!@#%^*-_=+?,特殊字符。
    
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --port
    optional    string    body    数据库端口信息。
    
    - MySQL数据库端口设置范围为1024～65535（其中12017和33071被RDS系统占用不可设置）。
    - PostgreSQL数据库端口修改范围为2100～9500。
    - Microsoft SQL Server实例的端口设置范围为1433和2100~9500（其中5355和5985不可设置。对于2017 EE、2017 SE、2017 Web版，5050、5353和5986不可设置。
    
    当不传该参数时，默认端口如下：
    
    - MySQL默认3306。
    - PostgreSQL默认5432。
    - Microsoft SQL Server默认1433。
  --replica_of_id
    optional    string    body    只读实例的主实例ID。创建只读实例时必选，其它场景不可选。
  --restore_point.backup_id
    optional    string    body    用于恢复的备份ID。当使用备份文件恢复时需要指定该参数。
  --restore_point.database_name.{*}
    optional    string    body    仅适用于SQL Server引擎，当有此参数时表示支持局部恢复和重命名恢复，恢复数据以局部恢复为主。
    
    - 新数据库名称不可与源实例数据库名称重名，新数据库名称为空，默认按照原数据库名进行恢复。
      注意：
      不填写该字段时，默认恢复全部数据库。
    
      示例：”database_name”:{“原库名”:”新库名”}
    
    - 新数据库名不能包含rdsadmin、master、msdb、tempdb、model或resource字段（不区分大小写）。
    - 数据库名称长度在1~64个字符之间，包含字母、数字、下划线或中划线，不能包含其他特殊字符。
  --restore_point.instance_id
    optional    string    body    源实例ID。
  --restore_point.restore_time
    optional    integer    body    恢复数据的时间点，格式为UNIX时间戳，单位是毫秒，时区为UTC。
  --restore_point.type
    optional    string    body    表示恢复方式，枚举值：
    
    - “backup”，表示使用备份文件恢复，按照此方式恢复时，“type”字段为非必选，“backup_id”必选。
    - “timestamp”，表示按时间点恢复，按照此方式恢复时，“type”字段必选，“restore_time”必选。
  --serverless_info.max_cap
    optional    string    body    Serverless型实例的最大算力，单位RCU，范围0.5~8，步进0.5。
  --serverless_info.min_cap
    optional    string    body    Serverless型实例的最小算力，单位RCU，范围0.5~8，步进0.5。
  --tags.[N].key
    optional    string    body    标签键。长度为1-128个unicode字符。
    可以包含任何语种字母、数字、空格和_.:=+-@，
    但首尾不能含有空格，不能以sys开头。
  --tags.[N].value
    optional    string    body    标签值。最大长度255个unicode字符。
    可以为空字符串。可以包含任何语种字母、数字、空格和_.:=+-@，
  --time_zone
    optional    string    body    时区。
    
    - 不选择时，各个引擎时区如下：
      - MySQL国内站、国际站默认为UTC时间。
      - PostgreSQL国内站、国际站默认为UTC时间。
      - Microsoft SQL Server国内站默认为China Standard Time，国际站默认为UTC时间。
    - MySQL和PostgreSQL引擎选择填写时，取值范围为UTC-12:00~UTC+12:00，且只支持整段时间，如UTC+08:00，不支持UTC+08:30。
    - Microsoft SQL Server引擎选择填写时，请参见“创建数据库实例”接口[表10](https://support.huaweicloud.com/api-rds/rds_01_0002.html#rds_01_0002__table613473883617) 时区与UTC偏移量对照表，填写时区列字符串，如：China Standard Time。
  --unchangeable_param.lower_case_table_names
    optional    string    body    表名大小写是否敏感，默认值是“1”，当前仅MySQL 8.0支持。
    取值范围：
    - 0：表名被存储成固定且表名称大小写敏感。
    - 1：表名将被存储成小写且表名称大小写不敏感。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_enlarge_strategy": {
      "limitSize": 1,
      "option": true,
      "stepPercent": 1,
      "triggerAvailablePercent": 1
    },
    "availability_zone": "cn-north-4a,cn-north-4b",
    "backup_strategy": {
      "keep_days": 1,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "collation": "value",
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "count": 1,
    "data_vip": "value",
    "datastore": {
      "complete_version": "value",
      "type": "value",
      "version": "value"
    },
    "disk_encryption_id": "value",
    "dry_run": true,
    "dsspool_id": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "rds.mysql.s1.large",
    "ha": {
      "mode": "Ha",
      "replication_mode": "value"
    },
    "is_auto_upgrade": true,
    "name": "value",
    "password": "value",
    "port": "3306",
    "region": "value",
    "replica_of_id": "value",
    "restore_point": {
      "backup_id": "value",
      "database_name": {
        "{*}": {
          "dbName1": "tableName1",
          "dbName2": "tableName2"
        }
      },
      "instance_id": "value",
      "restore_time": 1,
      "type": "value"
    },
    "security_group_id": "value",
    "serverless_info": {
      "max_cap": "value",
      "min_cap": "value"
    },
    "subnet_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "time_zone": "value",
    "unchangeable_param": {
      "lower_case_table_names": "value"
    },
    "volume": {
      "size": 1,
      "type": "value"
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
hcloud RDS CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance": {
    "availability_zone": "bbb",
    "backup_strategy": {
      "keep_days": 12,
      "start_time": "08:15-09:15"
    },
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "datastore": {
      "type": "MySQL",
      "version": "5.6"
    },
    "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
    "enterprise_project_id": "fdsa-3rds",
    "flavor_ref": "rds.mysql.s1.large",
    "name": "rds-instance-rep2",
    "password": "Test@12345678",
    "port": "8635",
    "region": "aaa",
    "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
    "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
    "time_zone": "UTC+04:00",
    "volume": {
      "size": 100,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
  },
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
