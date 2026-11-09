# CreateGaussDbInstance

创建数据库实例，仅支持IAM5的新平面认证方式（AK/SK认证方式）。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v5/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Subscription-Agency
    optional    string    header    委托urn。使用RAM共享的KMS秘钥创建包周期实例时必填,格式iam::{account_id}:agency:{agency_name}。
  --X-Language
    optional    string    header    语言
  --availability_zone
    required    string    body    可用区ID。
    
    GaussDB取值范围：非空，可选部署在同一可用区或三个不同可用区，可用区之间用逗号隔开。详见示例。
    
    - 部署在同一可用区：需要输入三个相同的可用区。例如：部署在“cn-north-4a”可用区，则需要在此处输入"cn-north-4a,cn-north-4a,cn-north-4a"。
    - 部署在三个不同可用区：需要分别输入三个不同的可用区。
    取值范围：非空，请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
  --datastore.type
    required    string    body    数据库引擎，不区分大小写，取值如下：
    
    GaussDB。
  --flavor_ref
    required    string    body    规格码，取值范围：非空。参考[表1](https://support.huaweicloud.com/api-opengauss/opengauss_api_0037.html#opengauss_api_0037__ted9b9d433c8a4c52884e199e17f94479)中GaussDB的“规格编码”列内容获取。
  --ha.consistency
    required    string    body    指定实例一致性类型，当创建分布式模式实例时，该字段值必传，当创建主备模式实例时，该字段值不传。取值范围：strong（强一致性） | eventual(最终一致性)，不分区大小写。
  --ha.mode
    required    string    body    GaussDB为分布式时，取值：enterprise；为集中式时，取值：centralization_standard。不区分大小写。
  --ha.replication_mode
    required    string    body    备机同步参数。
    
    取值：
    
    GaussDB为“sync"
    
    说明：
    - “sync”为同步模式。
  --name
    required    string    body    实例名称。
    用于表示实例的名称，同一租户下，同类型的实例名可重名。
    
    取值范围：4~64个字符之间，必须以字母开头，区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
  --password
    required    string    body    数据库密码。必选。
    
    取值范围：
    
    '非空； 至少包含大写字母（A-Z），小写字母（a-z），数字（0-9），非字母数字字符（限定为~!@#%^*-_=+?,）四类字符中的三类字符；长度8~32个字符。'
    
    '建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。'
  --region
    required    string    body    区域ID。
    
    取值范围：非空，请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
  --security_group_id
    required    string    body    指定实例所属的安全组。如果不需要指定安全组，请联系客服申请白名单。
    
    - 方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询安全组列表](https://support.huaweicloud.com/api-vpc/vpc_sg01_0003.html)。
  --subnet_id
    required    string    body    子网的网络ID信息，获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --volume.size
    required    integer    body    磁盘大小。例如：该参数填写为“40”，表示为创建的实例分配40GB的磁盘空间。
    
    取值范围：（分片数*40GB）~（分片数*16TB），且大小只能为分片数*40的整数倍。
  --volume.type
    required    string    body    磁盘类型。  仅支持ULTRAHIGH和ESSD，区分大小写，分别表示SSD和急速云盘。
  --vpc_id
    required    string    body    虚拟私有云ID，获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。
  --backup_strategy.keep_days
    optional    integer    body    指定备份文件的可保存天数。
    
    取值范围：0～732。该参数缺省或为0时，默认填写为7天。
  --backup_strategy.start_time
    optional    string    body    备份时间段。自动备份将在该时间段内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    - HH取值必须比hh大1。
    - mm和MM取值必须相同，且取值必须为00。
    取值示例：
    
    - 08:00-09:00
    - 23:00-00:00
  --charge_info.charge_mode
    optional    string    body    计费模式。postPaid：后付费，即按需付费。prePaid：预付费，即包年/包月。
  --charge_info.is_auto_pay
    optional    boolean    body    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    
    true，表示自动从账户中支付。
    false，表示手动从账户中支付，默认为该支付方式。
  --charge_info.is_auto_renew
    optional    boolean    body    创建包周期实例时可指定，表示是否自动续订，续订时会自动支付。
    按月订购时续订周期默认为1个月，按年订购时续订周期默认为1年，续订周期可自定义修改。
    
    true，表示自动续订。
    false，表示不自动续订，默认为该方式。
  --charge_info.period_num
    optional    integer    body    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
    
    当传入浮点型时，会自动截取为整型。
  --charge_info.period_type
    optional    string    body    订购周期类型。month：包月。year：包年。
    说明：
    “charge_mode”为“prePaid”时生效，且为必选值。
  --configuration_id
    optional    string    body    参数模板ID。当不传该参数时，使用系统默认的参数模板。
  --coordinator_num
    optional    integer    body    仅分布式形态需要填写该参数。协调节点数量，取值范围1~9。CN数量必须小于或等于两倍的分片数。
  --datastore.version
    optional    string    body    数据库版本。不填时，默认为当前最新版本。
    
    GaussDB支持的版本参考[查询数据库引擎的版本](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=GaussDBforopenGauss&api=ListDatastores)。
  --disk_encryption_id
    optional    string    body    用于磁盘加密的密钥ID，默认为空。
  --enable_force_switch
    optional    boolean    body    enable_force_switch表示是否开启备机强升主功能，enable_force_switch=true表示开启备机强升主功能，enable_force_switch=false表示关闭，默认关闭。仅支持1.2.2及以上版本。
    
    说明：
    
    备机强升主功能适用场景：在主机发生故障后，为了保障集群的可用性，强制拉起备机作为新主机对外提供服务的场景。 本功能在集群故障状态下，以丢失部分数据为代价换取集群尽可能快的恢复服务。本功能是集群状态为不可用时的一个逃生方法，如果操作者不清楚备机强升后丢失数据对业务的影响，请勿使用本功能。 备机强升主相关介绍请参考《故障处理》备机强升主章节。
  --enable_single_float_ip
    optional    boolean    body    单浮动IP策略，仅主备版支持。默认值是false，表示不开启单浮动IP策略。 取值范围： true：开启单浮动IP策略，实例将只有一个浮动IP绑定主节点，如果发生主备倒换，浮动IP不会发生变化。 false：不开启单浮动IP策略，每个节点都会绑定一个浮动IP，如果发生主备倒换，浮动IP会发生变化。
    说明： 仅支持3.206及以上版本的主备版实例。
  --enterprise_project_id
    optional    string    body    企业项目ID。只有企业租户时该参数才生效。
    
    使用请参考《企业管理 API参考》的“[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)”响应消息表“enterprise_project字段数据结构说明”的“id”。
  --ha.instance_mode
    optional    string    body    指定创建实例的产品类型，创建企业版实例时传空值或者enterprise，创建基础版实例时需要指定instance_mode的值为basic，创建生态版实例时需要指定instance_mode的值为ecology。
  --port
    optional    string    body    数据库对外开放的端口，不填默认为8000，可选范围为：1024-39998。限制端口： 2378,2379,2380,4999,5000,5999,6000,6001,8097,8098,12016,12017,20049,20050,21731,21732,32122,32123,32124。
    
    - GaussDB数据库端口当前只支持设置为8000，当不传该参数时，默认端口为8000。
  --replica_num
    optional    integer    body    实例副本数，支持取值3。不填默认为3。仅支持1.3.0及以上版本的实例。
  --sharding_num
    optional    integer    body    仅分布式形态需要填写该参数。分片数量，取值范围1~9。
  --time_zone
    optional    string    body    UTC时区。
    
    - 不选择时，GaussDB国内站、默认为UTC时间。
    - 选择填写时，取值范围为UTC-12:00~UTC+12:00，且只支持整段时间，如UTC+08:00，不支持UTC+08:30。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss CreateGaussDbInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateGaussDbInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "cn-north-4a,cn-north-4a,cn-north-4a",
    "backup_strategy": {
      "keep_days": 0,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "postPaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "month"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "coordinator_num": 1,
    "datastore": {
      "type": "GaussDB",
      "version": "1.4"
    },
    "disk_encryption_id": "string",
    "enable_force_switch": false,
    "enable_single_float_ip": false,
    "enterprise_project_id": "string",
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
    "ha": {
      "consistency": "strong",
      "instance_mode": "enterprise",
      "mode": "enterprise",
      "replication_mode": "sync"
    },
    "name": "string",
    "password": "string",
    "port": "3306",
    "region": "string",
    "replica_num": 3,
    "security_group_id": "string",
    "sharding_num": 1,
    "subnet_id": "string",
    "time_zone": "string",
    "volume": {
      "size": 40,
      "type": "ULTRAHIGH"
    },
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
hcloud GaussDBforopenGauss CreateGaussDbInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance.id
    string    实例ID。
  instance.name
    string    实例名称。用于表示实例的名称，同一租户下，同类型的实例名称可相同。
    
    取值范围：4~64个字符之间，必须以字母开头，不区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
  instance.status
    string    实例状态。如BUILD，表示创建中。
    
    仅创建按需实例时会返回该参数。
  instance.datastore.type
    string    数据库引擎，不区分大小写，取值如下：
    
    GaussDB
  instance.datastore.version
    string    数据库版本。
  instance.ha.mode
    string    GaussDB 分布式模式，返回值为：enterprise（企业版）；主备版，返回值为：centralization_standard(主备版)。
  instance.ha.replication_mode
    string    备机同步参数。
    
    取值：
    
    GaussDB为“sync”。
    说明：
    - “sync”为同步模式。
  instance.ha.consistency
    string    GaussDB的预留参数：指定实例一致性类型，取值范围：strong（强一致性） | eventual(最终一致性)。
  instance.ha.consistency_protocol
    string    指定副本一致性协议类型，取值范围：quorum | paxos。不填时，默认为quorum。
  instance.replica_num
    integer    实例副本数。
  instance.backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    - HH取值必须比hh大1。
    - mm和MM取值必须相同，且取值必须为00。
    取值示例：
    
    - 08:00-09:00
    - 23:00-00:00
  instance.backup_strategy.keep_days
    integer    指定已生成备份文件的可保存天数。
    
    取值范围：1～732。
    
    如果请求体中不填写“backup_strategy”字段，则响应体中 “keep_days”默认返回“7”。
  instance.port
    string    数据库端口信息，与请求参数相同。
  instance.enterprise_project_id
    string    项目标签。
  instance.flavor_ref
    string    规格码，取值范围：非空。参考[表1](https://support.huaweicloud.com/api-opengauss/opengauss_api_0037.html#opengauss_api_0037__ted9b9d433c8a4c52884e199e17f94479)中GaussDB的“规格编码”列内容获取。
  instance.volume.type
    string    磁盘类型。
    
    取值如下，区分大小写：
    
    - ULTRAHIGH，表示SSD。
    - ESSD，表示急速云盘
  instance.volume.size
    integer    磁盘大小。
    
    GaussDB分布式实例创建时需指定大小：要求必须为（分片数 * 40GB）的倍数，取值范围：（分片数*40GB）~（分片数*16TB）。
  instance.region
    string    区域ID。
  instance.availability_zone
    string    可用区ID。
  instance.vpc_id
    string    虚拟私有云ID。
  instance.subnet_id
    string    子网的网络ID信息。
  instance.security_group_id
    string    实例所属的安全组。
  instance.charge_info.charge_mode
    string    计费模式。postPaid：后付费，即按需付费。prePaid：预付费，即包年/包月。
  instance.charge_info.period_type
    string    订购周期类型。month：包月。year：包年。
    说明：
    “charge_mode”为“prePaid”时生效，且为必选值。
  instance.charge_info.period_num
    integer    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
  instance.charge_info.is_auto_renew
    boolean    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    true，表示自动续订。
    false，表示不自动续订，默认为该方式。
  instance.charge_info.is_auto_pay
    boolean    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    
    true，表示自动从账户中支付。
    false，表示手动从账户中支付，默认为该支付方式。
  job_id
    string    实例创建的任务id。
    
    仅创建按需实例时会返回该参数。
  order_id
    string    创建实例的订单ID。
    
    仅创建包周期实例时会返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance": {
    "availability_zone": "cn-north-4a,cn-north-4a,cn-north-4a",
    "backup_strategy": {
      "keep_days": 7,
      "start_time": "17:00-18:00"
    },
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "datastore": {
      "type": "GaussDB",
      "version": "1.1"
    },
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.2xlarge.8.in",
    "ha": {
      "consistency": "strong",
      "mode": "Enterprise",
      "replication_mode": "sync"
    },
    "id": "ad8cd1440aa94a02ae4580fcbebb3143in14",
    "name": "user1-v5-independent",
    "port": "8000",
    "region": "cn-north-4",
    "replica_num": 3,
    "security_group_id": "c6123999-8532-421c-9db6-e078013ff58f",
    "status": "BUILD",
    "subnet_id": "54a44bec-e36f-441e-86bb-d749ace9c189",
    "volume": {
      "size": 120,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "1f011c32-2de2-4aa8-a161-9498dbcef329"
  },
  "job_id": "30f2790a-a5b6-4a13-a5ab-733c746609af"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
