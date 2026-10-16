# CreateCluster

该接口用于创建集群。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster.datastore.type
    required    string    body    引擎类型，目前只支持elasticsearch。
  --cluster.datastore.version
    required    string    body    Esasticsearch引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  --cluster.instance.flavorRef
    required    string    body    实例规格名称。可以使用[获取实例规格列表](ListFlavors.xml)的name属性确认当前拥有的规格信息。
  --cluster.instance.nics.netId
    required    string    body    子网ID(网络ID)。
  --cluster.instance.nics.securityGroupId
    required    string    body    安全组ID。
  --cluster.instance.nics.vpcId
    required    string    body    指定虚拟私有云ID，用于集群网络配置。
  --cluster.instance.volume.size
    required    integer    body    卷大小，必须大于0且为4和10的公倍数，磁盘规格大小可以通过[获取实例规格列表](ListFlavors.xml)中diskrange属性获得。 单位：GB。
  --cluster.instance.volume.volume_type
    required    string    body    卷类型。
    
    - COMMON：普通I/O。
    - HIGH：高I/O。
    - ULTRAHIGH：超高I/O。
    - ESSD：极速SSD。
  --cluster.instanceNum
    required    integer    body    集群实例个数，取值范围为1~32。
  --cluster.name
    required    string    body    集群名称。4～32个字符，只能包含数字、字母、中划线和下划线，且必须以字母开头。
  --cluster.adminPwd
    optional    string    body    安全模式下集群管理员admin的密码，只有在创建集群时authorityEnable设置为true时需要设置此参数。
    
    
    - 管理员密码需要满足规则：
    
      - 可输入的字符串长度为8-32个字符。
    
      - 密码至少包含大写字母，小写字母，数字和特殊字符中的三类，其中可输入的特殊字符为：~!@#$%^&*()-_=+\\|[{}];:,<.>/?。
    
    
    - 安全集群的密码会进行弱口令校验，建议设置安全性高的密码。
  --cluster.authorityEnable
    optional    boolean    body    是否开启认证，取值范围为true或false。默认关闭认证功能。
    
    - true：表示集群开启认证。
    - false：表示集群不开启认证。
    
    >此参数只有6.5.4及之后版本支持。
  --cluster.backupStrategy.agency
    optional    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
    
    >如果bucket、basePath和agency三个参数同时为空，则系统会自动创建OBS桶和IAM代理（若创建失败，则需要手工配置正确的参数）。
  --cluster.backupStrategy.basePath
    optional    string    body    快照在OBS桶中的存放路径。
  --cluster.backupStrategy.bucket
    optional    string    body    备份使用的OBS桶名称。
  --cluster.backupStrategy.frequency
    optional    string    body    快照速率参数。
  --cluster.backupStrategy.keepday
    optional    integer    body    自动创建快照的保留天数。取值范围：1-90。
  --cluster.backupStrategy.maxRestoreBytesPerSeconds
    optional    string    body    配置每个节点的最大恢复速率（每秒），即当恢复的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际恢复速率不一定能达到该值，会受OBS、磁盘等影响。
  --cluster.backupStrategy.maxSnapshotBytesPerSeconds
    optional    string    body    配置每个节点的最大备份速率（每秒），即当备份的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际备份速率不一定能达到该值，会受OBS、磁盘等影响。
  --cluster.backupStrategy.period
    optional    string    body    每天自动创建快照的时间点。只支持整点，后面需加上时区，格式为“HH:mm z”，“HH:mm”表示整点时间，“z”表示时区。比如“00:00 GMT+08:00”、“01:00 GMT+08:00”等。
  --cluster.backupStrategy.prefix
    optional    string    body    自动创建的快照的前缀，需要用户自己手动输入。只能包含1~32位小写字母、数字、中划线或者下划线，并且以小写字母开头。
  --cluster.enterprise_project_id
    optional    string    body    企业项目ID。创建集群时，给集群绑定企业项目ID。最大长度36个字符，带"-"连字符的UUID格式，或者是字符串"0"。"0"表示默认企业项目。
  --cluster.httpsEnable
    optional    boolean    body    设置是否进行通信加密。取值范围为true或false。默认关闭通信加密功能。当httpsEnable设置为true时，authorityEnable字段需要设置为true。
    
    
    - true：表示集群进行通信加密。
    
    - false：表示集群不进行通信加密。
    
    
    >此参数只有6.5.4及之后版本支持。
  --cluster.instance.availability_zone
    optional    string    body    可用区。需要指定可用区的名称（可用分区名称）。
    默认指定单AZ。指定多AZ时，各个可用分区名称需要使用英文逗号（,）分隔，以“华北-北京四”为例，选择三AZ时，availability_zone取值为cn-north-4a,cn-north-4b,cn-north-4c。如果使用单AZ，availability_zone默认取值为空。
    >说明
    	 选择多AZ时，各个可用分区名称不能重复输入，并且要求节点个数大于等于AZ个数。
       	 如果节点个数为AZ个数的倍数，节点将会均匀的分布到各个AZ。如果节点个数不为AZ个数的倍数时，各个AZ分布的节点数量之差的绝对值小于等于1。
        可用分区名称，请在[[地区和终端节点](https://developer.huaweicloud.com/endpoint?CSS)](tag:hws)[[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CSS)](tag:hk_hws)获取。
  --cluster.payInfo.isAutoPay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1:是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
  --cluster.payInfo.isAutoRenew
    optional    integer    body    是否自动续订，为空时表示不自动续订。
    - 1: 自动续订。
    - 0：不自动续订（默认）。
  --cluster.payInfo.payModel
    optional    integer    body    订购周期类型。
    - 2: 包月。
    - 3: 包年。
  --cluster.payInfo.period
    optional    integer    body    订购周期数。
    - 若payModel为2，则有效值为1-9。
    - 若payModel为3，则有效值为1-3。
  --cluster.tags.[N].key
    optional    string    body    集群标签的key值。可输入的字符串长度为1~36个字符。只能包含数字、字母、中划线"-"和下划线"_"。
  --cluster.tags.[N].value
    optional    string    body    集群标签的value值。可输入的字符串长度为0~43个字符。只能包含数字、字母、中划线"-"和下划线"_"。
```

## 请求示例

1. 执行 `hcloud CSS CreateCluster/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateCluster/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster": {
      "adminPwd": "value",
      "authorityEnable": true,
      "backupStrategy": {
        "agency": "value",
        "basePath": "value",
        "bucket": "value",
        "frequency": "value",
        "keepday": 1,
        "maxRestoreBytesPerSeconds": "value",
        "maxSnapshotBytesPerSeconds": "value",
        "period": "value",
        "prefix": "value"
      },
      "datastore": {
        "type": "value",
        "version": "value"
      },
      "enterprise_project_id": "value",
      "httpsEnable": true,
      "instance": {
        "availability_zone": "value",
        "flavorRef": "value",
        "nics": {
          "netId": "value",
          "securityGroupId": "value",
          "vpcId": "value"
        },
        "volume": {
          "size": 1,
          "volume_type": "value"
        }
      },
      "instanceNum": 1,
      "name": "value",
      "payInfo": {
        "isAutoPay": 1,
        "isAutoRenew": 1,
        "payModel": 1,
        "period": 1
      },
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.id
    string    集群ID。
  cluster.name
    string    集群名称。
  orderId
    string    订单号。若创建的是包周期集群，则只返回ordeld参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
