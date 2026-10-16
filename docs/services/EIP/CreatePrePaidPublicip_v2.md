# CreatePrePaidPublicip

申请包年包月的弹性公网IP。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/publicips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth.share_type
    required    string    body    功能说明：带宽类型
    取值范围：PER，WHOLE(PER为独占带宽，WHOLE是共享带宽)。
    约束：该字段为WHOLE时，必须指定带宽ID。
  --publicip.type
    required    string    body    功能说明：弹性公网IP的类型
     取值范围：5_telcom（电信），5_union（联通），5_bgp（全动态BGP），5_sbgp（静态BGP），5_ipv6
     东北-大连：5_telcom、5_union
     华南-广州：5_bgp、5_sbgp
     华东-上海二：5_bgp、5_sbgp
     华北-北京一：5_bgp、5_sbgp、5_ipv6
     亚太-香港：5_bgp
     亚太-曼谷：5_bgp
     亚太-新加坡：5_bgp
     非洲-约翰内斯堡：5_bgp
     西南-贵阳一：5_bgp、5_sbgp
     华北-北京四：5_bgp、5_sbgp
     约束：必须是系统具体支持的类型publicip_id为IPv4端口，所以"publicip_type"字段未给定时，默认为5_bgp。
  --bandwidth.charge_mode
    optional    string    body    功能说明：按流量计费还是按带宽计费。
    取值范围：bandwidth，traffic。
     不填或为空时默认是bandwidth。
     其中IPv6国外默认是bandwidth，国内默认是traffic。取值为traffic，表示流量计费。
  --bandwidth.id
    optional    string    body    功能说明：带宽ID
     创建WHOLE类型带宽的弹性公网IP时可以指定之前的共享带宽创建
     取值范围：WHOLE类型的带宽ID
  --bandwidth.name
    optional    string    body    功能说明：带宽名称
     取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
     如果share_type是PER，该参数必须带,如果share_type是WHOLE并且id有值，该参数会忽略。
  --bandwidth.size
    optional    integer    body    功能说明：带宽大小
     取值范围：默认1Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
     约束：share_type是PER，该参数必须带，如果share_type是WHOLE并且id有值，该参数会忽略。
     注意：调整带宽时的最小单位会根据带宽范围不同存在差异。
     小于等于300Mbit/s：默认最小单位为1Mbit/s。
     300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
     大于1000Mbit/s：默认最小单位为500Mbit/s。
  --enterprise_project_id
    optional    string    body    企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
     创建弹性公网IP时，给弹性公网IP绑定企业项目ID。
     不指定该参数时，默认值是 0
  --extendParam.charge_mode
    optional    string    body    功能说明：付费方式（预付费、按需付费；预付费，即包周期付费）
     取值范围：
     prePaid -预付费，即包年包月；
     postPaid-后付费，即按需付费；
     后付费的场景下，extendParam的其他字段都会被忽略。
  --extendParam.is_auto_pay
    optional    boolean    body    功能说明：下单订购后，是否自动从客户的账户中支付
     取值范围：
     true：自动支付，从账户余额自动扣费
     false：只提交订单不支付，需要客户手动去支付
     约束：自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
  --extendParam.is_auto_renew
    optional    boolean    body    功能说明：是否自动续订
     取值范围：
     false：不自动续订
     true：自动续订
     约束：到期后，默认自动续订1个月（自动续订时间后续可能会变化），详情可联系客服咨询。
  --extendParam.period_num
    optional    integer    body    功能说明：订购周期数
     取值范围：(后续会随运营策略变化)
     period_type为month时，为[1,9]
     period_type为year时，为[1,3]
     约束：同period_type约束。
  --extendParam.period_type
    optional    string    body    功能说明：订购资源的周期类型（包年、包月等）
     取值范围：
     month-月
     year-年
     约束：如果用包周期共享带宽创建时（即携带共享带宽id创建弹性公网IP）此字段可不填。付费方式是预付费且不是使用共享带宽创建IP时，该字段必选；
     使用共享带宽创建IP时，带宽资源到期时间与IP的到期时间相同。
  --publicip.alias
    optional    string    body    功能说明：弹性公网IP名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --publicip.ip_version
    optional    integer    body    功能说明：弹性公网IP的版本
     取值范围：4、6，分别表示创建ipv4和ipv6
     约束：必须是系统具体支持的类型
     不填或空字符串时，默认创建ipv4
  --publicip.port_id
    optional    string    body    功能说明：端口id
     约束：必须是存在的端口id，如果该端口不存在或端口已绑定EIP则会提示出错。
```

## 请求示例

1. 执行 `hcloud EIP CreatePrePaidPublicip/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP CreatePrePaidPublicip/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "value",
      "id": "value",
      "name": "value",
      "share_type": "value",
      "size": 1
    },
    "enterprise_project_id": "value",
    "extendParam": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "publicip": {
      "alias": "value",
      "ip_version": 1,
      "port_id": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP CreatePrePaidPublicip/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip.bandwidth_size
    integer    带宽大小，单位为Mbit/s。
  publicip.create_time
    string    弹性公网IP申请时间（UTC时间）
  publicip.id
    string    弹性公网IP唯一标识
  publicip.public_ip_address
    string    IPv4时是申请到的弹性公网IP地址，IPv6时是IPv6地址对应的IPv4地址
  publicip.status
    string    功能说明：弹性公网IP的状态
     取值范围：冻结FREEZED，绑定失败BIND_ERROR，绑定中BINDING，释放中PENDING_DELETE， 创建中PENDING_CREATE，创建中NOTIFYING，释放中NOTIFY_DELETE，更新中PENDING_UPDATE， 未绑定DOWN ，绑定ACTIVE，绑定ELB，绑定VPN，失败ERROR。
  publicip.tenant_id
    string    项目ID
  publicip.type
    string    功能说明：弹性IP弹性公网IP的类型
     取值范围：5_telcom（电信），5_union（联通），5_bgp（全动态BGP），5_sbgp（静态BGP），5_ipv6
     东北-大连：5_telcom、5_union
     华南-广州：5_bgp、5_sbgp
     华东-上海二：5_bgp、5_sbgp
     华北-北京一：5_bgp、5_sbgp、5_ipv6
     亚太-香港：5_bgp
     亚太-曼谷：5_bgp
     亚太-新加坡：5_bgp
     非洲-约翰内斯堡：5_bgp
     西南-贵阳一：5_bgp、5_sbgp
     华北-北京四：5_bgp、5_sbgp
     约束：必须是系统具体支持的类型publicip_id为IPv4端口，所以"publicip_type"字段未给定时，默认为5_bgp。
  publicip.public_ipv6_address
    string    IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  publicip.ip_version
    integer    IP版本信息，取值范围是4和6
  publicip.enterprise_project_id
    string    企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
     创建弹性公网IP时，给弹性公网IP绑定企业项目ID。
  publicip.alias
    string    功能说明：弹性公网IP名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  order_id
    string    订单号（预付费场景返回该字段）
  publicip_id
    string    弹性公网IP的ID（预付费场景返回该字段）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS1802081410IMDRN",
  "publicip_id": "f588ccfa-8750-4d7c-bf5d-2ede24414706"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
