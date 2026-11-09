# CreateRestoreInstance

根据备份恢复新实例。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /02 /v3/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --availability_zone
    required    string    body    可用区ID。
    
    GaussDB取值范围：非空，可选部署在同一可用区或三个不同可用区，可用区之间用逗号隔开。详见示例。
    
    - 部署在同一可用区：需要输入三个相同的可用区。例如：部署在“cn-north-4a”可用区，则需要在此处输入"cn-north-4a,cn-north-4a,cn-north-4a"。
    - 部署在三个不同可用区：需要分别输入三个不同的可用区。
    取值范围：非空，请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
  --flavor_ref
    required    string    body    规格码，取值范围：非空。参考[表1](https://support.huaweicloud.com/api-opengauss/opengauss_api_0037.html#opengauss_api_0037__ted9b9d433c8a4c52884e199e17f94479)中GaussDB 的“规格编码”列内容获取。
  --name
    required    string    body    实例名称。
    用于表示实例的名称，同一租户下，同类型的实例名可重名。
    取值范围：4~64个字符之间，必须以字母开头，区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
  --password
    required    string    body    数据库密码。
    
    取值范围：
    
    非空，由大小写字母、数字和特殊符号~!@#%^*-_=+?组成，长度8~32个字符。
    
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --restore_point.backup_id
    required    string    body    用于恢复的备份ID。
  --restore_point.instance_id
    required    string    body    源实例ID。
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
    optional    string    body    参数组ID，当不传该参数时，使用系统默认的参数模板。
  --disk_encryption_id
    optional    string    body    用于磁盘加密的密钥ID，默认为空。
  --enable_force_switch
    optional    boolean    body    enable_force_switch表示是否开启备机强升主功能，仅支持取值true，false。 enable_force_switch=true表示开启备机强升主功能，enable_force_switch=false表示关闭，默认关闭。仅支持1.2.2及以上版本。
    
    说明：
    
    备机强升主功能适用场景：在主机发生故障后，为了保障集群的可用性，强制拉起备机作为新主机对外提供服务的场景。 本功能在集群故障状态下，以丢失部分数据为代价换取集群尽可能快的恢复服务。本功能是集群状态为不可用时的一个逃生方法，如果操作者不清楚备机强升后丢失数据对业务的影响，请勿使用本功能。 备机强升主相关介绍请参考《故障处理》备机强升主章节。
  --enable_parallel_restore
    optional    boolean    body    是否支持备份并行恢复。当不传该参数时，企业版默认为不支持，主备版默认支持。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --port
    optional    string    body    数据库对外开放的端口，不填默认为8000，可选范围为：1024-39998。限制端口： 2378,2379,2380,4999,5000,5999,6000,6001,8097,8098,12016,12017,20049,20050,21731,21732,32122,32123,32124。
    
    - GaussDB数据库端口当前只支持设置为8000，当不传该参数时，默认端口为8000。
  --time_zone
    optional    string    body    时区。
    
    - 不选择时，国内站默认为UTC+08:00，国际站默认为UTC时间。
    - 选择填写时，取值范围为UTC-12:00~UTC+12:00，且只支持整段时间，如UTC+08:00，不支持UTC+08:30。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss CreateRestoreInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateRestoreInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az1,az2",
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
    "disk_encryption_id": "24ae42b5-4009-4ea2-b66a-0b211e424dab",
    "enable_force_switch": false,
    "enable_parallel_restore": false,
    "enterprise_project_id": "24ae42b5-4009-4ea2-b66a-0b211e424dab",
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.2xlarge.8.in",
    "name": "test",
    "password": "test@1234",
    "port": "8000",
    "restore_point": {
      "backup_id": "8f643d252d834a4c916b2db4322f99552734br14",
      "instance_id": "b000d7c91f1749da87315700793a11d4in14"
    },
    "security_group_id": "7aa51dbf-5b63-40db-9724-dad3c4828b58",
    "subnet_id": "f1df08c5-71d1-406a-aff0-de435a51007b",
    "time_zone": "UTC+08:00",
    "volume": {
      "size": 40,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss CreateRestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance.id
    string    实例id
  instance.name
    string    实例名称。
    用于表示实例的名称，同一租户下，同类型的实例名可重名。
    取值范围：4~64个字符之间，必须以字母开头，区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
  instance.status
    string    实例状态。如BUILD，表示创建中。
    仅创建按需实例时会返回该参数。
  instance.datastore.type
    string    数据库引擎，不区分大小写，取值如下：
    
    GaussDB(for openGauss)
  instance.datastore.version
    string    数据库版本。
  instance.ha.mode
    string    GaussDB 分布式模式，返回值为：Enterprise（企业版）；主备版，返回值为：Ha(主备版)。
  instance.ha.replication_mode
    string    备机同步参数。
    
    取值：
    
    GaussDB为“sync”。
    说明：
    - “sync”为同步模式。
  instance.ha.consistency
    string    GaussDB的预留参数：指定实例一致性类型，取值范围：strong（强一致性） | eventual(最终一致性)。
  instance.port
    string    数据库端口信息。 当不传该参数时，默认端口8000。
  instance.volume.type
    string    磁盘类型。
    
    取值如下，区分大小写：
    
    - ULTRAHIGH，表示SSD。
    - ESSD，表示急速云盘
  instance.volume.size
    integer    磁盘大小。
    
    GaussDB分布式实例创建时需指定大小：要求必须为（分片数 * 40GB）的倍数，取值范围：（分片数*40GB）~（分片数*16TB）。
  instance.replica_num
    integer    实例副本数。
  instance.region
    string    区域ID。创建主实例时必选，其它场景不可选。
    取值参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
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
  instance.flavor_ref
    string    规格码。
  instance.availability_zone
    string    可用区ID。GaussDB取值范围：非空，可选部署在同一可用区或三个不同可用区，可用区之间用逗号隔开。
    取值参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
  instance.vpc_id
    string    虚拟私有云ID。
  instance.subnet_id
    string    子网ID。
  instance.security_group_id
    string    安全组ID。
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
    
    当传入浮点型时，会自动截取为整型。
  instance.charge_info.is_auto_renew
    boolean    创建包周期实例时可指定，表示是否自动续订，续订时会自动支付。
    按月订购时续订周期默认为1个月，按年订购时续订周期默认为1年，续订周期可自定义修改。
    
    true，表示自动续订。
    false，表示不自动续订，默认为该方式。
  instance.charge_info.is_auto_pay
    boolean    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    
    true，表示自动从账户中支付。
    false，表示手动从账户中支付，默认为该支付方式。
  job_id
    string    恢复新实例的任务id。
    
    仅恢复按需实例时会返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance": {
    "availability_zone": "bbb,ccc",
    "backup_strategy": {
      "keep_days": 12,
      "start_time": "08:00-09:00"
    },
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "datastore": {
      "type": "GaussDB(for openGauss)",
      "version": "1.4"
    },
    "enable_parallel_restore": false,
    "enterprise_project_id": "fdsa-3rds",
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.2xlarge.8.in",
    "ha": {
      "consistency": "strong",
      "mode": "enterprise",
      "replication_mode": "sync"
    },
    "id": "2gfdsh844a4023a776fc5c5fb71fb4in14",
    "name": "opengauss-instance-rep2",
    "port": "8000",
    "region": "regionA",
    "replica_num": 3,
    "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
    "status": "BUILD",
    "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
    "time_zone": "UTC+04:00",
    "volume": {
      "size": 160,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
  },
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
