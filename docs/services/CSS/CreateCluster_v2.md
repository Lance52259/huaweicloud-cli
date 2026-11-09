# CreateCluster

该接口用于创建拥有多种不同节点类型（ess，ess-cold，ess-client，ess-master）组合的集群。

- 云服务：CSS（CSS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster.availability_zone
    required    string    body    可用区。
  --cluster.datastore.type
    required    string    body    引擎类型，支持elasticsearch。
  --cluster.datastore.version
    required    string    body    CSS集群引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  --cluster.name
    required    string    body    集群名称。4～32个字符，只能包含数字、字母、中划线和下划线，且必须以字母开头。
  --cluster.nics.netId
    required    string    body    子网ID(网络ID)。
  --cluster.nics.securityGroupId
    required    string    body    安全组ID。
  --cluster.nics.vpcId
    required    string    body    指定虚拟私有云ID，用于集群网络配置。
  --cluster.roles.[N].flavorRef
    required    string    body    实例规格名称。可以使用[获取实例规格列表](ListFlavors.xml)的name属性确认当前拥有的规格信息。
  --cluster.roles.[N].instanceNum
    required    integer    body    实例个数。
    - ess节点，选择范围：1~32个节点数量。
      - 若同时选择ess和ess-master时，可以选择1~200个节点数量。
    
      - 若同时选择ess和ess-client时，可以选择1~32个节点数量。
    
      - 若同时选择ess和ess-cold时，可以选择1~32个节点数量。
    - ess-master节点，选择范围：3~10内的奇数个节点数量。
    - ess-client节点，选择范围：1~32个节点数量。
    - ess-cold节点，选择范围：1~32个节点数量。
  --cluster.roles.[N].type
    required    string    body    实例类型(选择实例类型时应至少选择一个ess类型)。例如，
    
    - ess-master对应Master节点。
    - ess-client对应clinet节点。
    - ess-cold对应冷数据节点。
    - ess对应数据节点。
  --cluster.roles.[N].volume.size
    required    integer    body    卷大小，必须为大于0且为4和10的公倍数，磁盘规格大小可以通过[获取实例规格列表](ListFlavors.xml)中diskrange属性获得。 单位：GB。
    
    >ess-master节点和ess-client节点默认大小为40G，且不可更改。
  --cluster.roles.[N].volume.volume_type
    required    string    body    卷类型。
    
    - COMMON：普通I/O。
    - HIGH：高I/O。
    - ULTRAHIGH：超高I/O。
  --cluster.adminPwd
    optional    string    body    安全模式下集群管理员admin的密码，只有在创建集群时authorityEnable设置为true时需要设置此参数。
    
    - 参数范围：8~32个字符。
    
    - 参数要求：密码至少包含大写字母，小写字母，数字、特殊字符四类中的三类，其中可输入的特殊字符为：~!@#$%&*()-_=|[{}];:,<.>/?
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
  --cluster.desc
    optional    string    body    集群描述。
  --cluster.diskEncryption.systemCmkid
    optional    string    body    磁盘密钥ID。
  --cluster.diskEncryption.systemEncrypted
    optional    string    body    是否开启磁盘加密。通过磁盘加密对集群节点的数据盘进行KMS加密，保障数据存储的安全性。
  --cluster.enterprise_project_id
    optional    string    body    企业项目ID。创建集群时，给集群绑定企业项目ID。最大长度36个字符，带"-"连字符的UUID格式，或者是字符串"0"。"0"表示默认企业项目。
  --cluster.httpsEnable
    optional    boolean    body    设置是否进行通信加密。取值范围为true或false。默认关闭通信加密功能。当httpsEnable设置为true时，authorityEnable字段需要设置为true。
    - true：表示集群进行通信加密。
    - false：表示集群不进行通信加密。
    
    >此参数只有6.5.4及之后版本支持。
  --cluster.ipv6_enable
    optional    boolean    body    集群是否开启自动分配IPv6地址。
  --cluster.loadBalance.dualstackEnable
    optional    boolean    body    是否开启IPv4/IPv6双栈网络。
  --cluster.loadBalance.endpointWithDnsName
    optional    boolean    body    是否开启内网域名。
    - true： 开启内网域名。
    - false： 关闭内网域名。
  --cluster.loadBalance.professionVpcep
    optional    boolean    body    创建专业型终端节点。
  --cluster.loadBalance.vpcPermissions.[N]
    optional    array<string>    body    访问控制。
  --cluster.nics.ips.[N]
    optional    array<string>    body    节点IP信息，在指定IP创建集群时配置。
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
  --cluster.publicIPReq.eip.bandWidth.size
    optional    integer    body    带宽大小。
  --cluster.publicIPReq.eipId
    optional    string    body    弹性公网IP的ID。
  --cluster.publicIPReq.elbWhiteListReq.enableWhiteList
    optional    boolean    body    是否开启公网访问控制。
  --cluster.publicIPReq.elbWhiteListReq.whiteList
    optional    string    body    公网访问控制白名单。需要添加白名单的网段或ip，以逗号隔开，不可重复。
  --cluster.publicIPReq.publicBindType
    optional    string    body    是否自动绑定弹性公网IP。当前仅支持auto_assign为自动分配参数。
  --cluster.publicKibanaReq.eipSize
    optional    integer    body    带宽大小。
  --cluster.publicKibanaReq.elbWhiteList.enableWhiteList
    optional    boolean    body    是否开启kibana访问控制。
  --cluster.publicKibanaReq.elbWhiteList.whiteList
    optional    string    body    白名单。需要添加白名单的网段或ip，以逗号隔开，不可重复。
  --cluster.tags.[N].key
    optional    string    body    集群标签的key值。可输入的字符串长度为1~36个字符。只能包含数字、字母、中划线"-"和下划线"_"。
  --cluster.tags.[N].value
    optional    string    body    集群标签的value值。可输入的字符串长度为0~43个字符。只能包含数字、字母、中划线"-"和下划线"_"。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS CreateCluster/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateCluster/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster": {
      "adminPwd": "string",
      "authorityEnable": true,
      "availability_zone": "cn-north-4b",
      "backupStrategy": {
        "agency": "string",
        "basePath": "string",
        "bucket": "string",
        "frequency": "DAY",
        "keepday": 7,
        "maxRestoreBytesPerSeconds": 40,
        "maxSnapshotBytesPerSeconds": 40,
        "period": "16:00 GMT+08:00",
        "prefix": "snapshot"
      },
      "datastore": {
        "type": "elasticsearch",
        "version": "7.6.2"
      },
      "desc": "string",
      "diskEncryption": {
        "systemCmkid": "string",
        "systemEncrypted": "string"
      },
      "enterprise_project_id": "3e1c74a0-86a0-40e9-bdc9-c6b9e46cf81b",
      "httpsEnable": true,
      "ipv6_enable": true,
      "loadBalance": {
        "dualstackEnable": true,
        "endpointWithDnsName": true,
        "professionVpcep": true,
        "vpcPermissions": [
          {}
        ]
      },
      "name": "ES-Test",
      "nics": {
        "ips": [
          {}
        ],
        "netId": "af1c65ae-c494-4e24-acd8-81d6b355c9f1",
        "securityGroupId": "7e3fed21-1a44-4101-ab29-34e57124f614",
        "vpcId": "fccd753c-91c3-40e2-852f-5ddf76d1a1b2"
      },
      "payInfo": {
        "isAutoPay": 1,
        "isAutoRenew": 1,
        "payModel": 2,
        "period": 1
      },
      "publicIPReq": {
        "eip": {
          "bandWidth": {
            "size": 1
          }
        },
        "eipId": "string",
        "elbWhiteListReq": {
          "enableWhiteList": true,
          "whiteList": "10.0.0.47"
        },
        "publicBindType": "auto_assign"
      },
      "publicKibanaReq": {
        "eipSize": 1,
        "elbWhiteList": {
          "enableWhiteList": true,
          "whiteList": "10.0.0.47"
        }
      },
      "roles": [
        {
          "flavorRef": "ess.spec-4u16g",
          "instanceNum": 3,
          "type": "ess",
          "volume": {
            "size": 100,
            "volume_type": "COMMON"
          }
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS CreateCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
