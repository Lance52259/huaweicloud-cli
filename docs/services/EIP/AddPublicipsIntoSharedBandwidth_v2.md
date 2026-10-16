# AddPublicipsIntoSharedBandwidth

共享带宽插入弹性公网IP。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/bandwidths/{{bandwidth_id}}/insert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    带宽唯一标识
  --bandwidth.publicip_info.[N].publicip_id
    required    string    body    功能说明：带宽对应的弹性公网IP或IPv6端口PORT的唯一标识
  --bandwidth.publicip_info.[N].publicip_type
    optional    string    body    功能说明：若publicip_id为弹性公网IP的id，则该字段可自动忽略。若publicip_id为IPv6端口PORT的id，则该字段必填：5_dualStack(目前仅北京4局点支持)
```

## 请求示例

```bash
hcloud EIP AddPublicipsIntoSharedBandwidth/v2 --cli-profile=profileName --project_id=value --bandwidth_id=value --bandwidth.publicip_info.[N].publicip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth.bandwidth_type
    string    功能说明：带宽类型，共享带宽默认为share。
     取值范围：share，bgp，telcom，sbgp等。
     share：共享带宽
     bgp：动态bgp
     telcom ：联通
     sbgp：静态bgp
  bandwidth.charge_mode
    string    功能说明：按流量计费,按带宽计费还是按增强型95计费。
     取值范围：bandwidth，traffic，95peak_plus(按增强型95计费)不返回或者为空时表示是bandwidth。
     约束：只有共享带宽支持95peak_plus（按增强型95计费），按增强型95计费时需要指定保底百分比，默认是20%。
  bandwidth.id
    string    功能说明：带宽唯一标识
  bandwidth.name
    string    功能说明：带宽名称
     取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  bandwidth.publicip_info.[N].publicip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  bandwidth.publicip_info.[N].publicip_id
    string    功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidth.publicip_info.[N].publicip_type
    string    功能说明：弹性公网IP或者IPv6端口的类型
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
     约束：必须是系统具体支持的类型
  bandwidth.publicip_info.[N].publicipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidth.publicip_info.[N].ip_version
    integer    IP版本信息
     取值范围：
     4：IPv4
     6：IPv6
  bandwidth.billing_info
    string    功能说明：账单信息
     如果billinginfo不为空，说明是包周期的带宽
  bandwidth.share_type
    string    功能说明：带宽类型，标识是否是共享带宽
     取值范围：WHOLE，PER
     WHOLE表示共享带宽；PER，表示独享带宽
  bandwidth.size
    integer    功能说明：带宽大小
     取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  bandwidth.tenant_id
    string    功能说明：用户所属租户ID
  bandwidth.enterprise_project_id
    string    企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
     创建带宽时，给带宽绑定企业项目ID。
  bandwidth.status
    string    功能说明：带宽的状态
     取值范围：
     FREEZED：冻结
     NORMAL：正常
  bandwidth.enable_bandwidth_rules
    boolean    功能说明：是否开启企业级qos
    取值范围：true/false
  bandwidth.rule_quota
    integer    功能说明：带宽支持的最大分组规则数。
  bandwidth.bandwidth_rules.[N].id
    string    带宽规则ID
  bandwidth.bandwidth_rules.[N].name
    string    带宽规则名称
  bandwidth.bandwidth_rules.[N].admin_state_up
    boolean    配置状态，为False时配置不生效。
  bandwidth.bandwidth_rules.[N].egress_size
    integer    出网带宽最大值，单位M bps。取值范围[0,n]，其中n为所属带宽的带宽大小（size字段）。0表示设置为最大带宽。
  bandwidth.bandwidth_rules.[N].egress_guarented_size
    integer    出网保障带宽大小，单位M bps。取值范围[0,x]，其中x为所属带宽剩余的保障额。
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_type
    string    功能说明：弹性公网IP或者IPv6端口的类型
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
     约束：必须是系统具体支持的类型
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidth.bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    IP版本信息
     取值范围：
     4：IPv4
     6：IPv6
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth": {
    "bandwidth_rules": [],
    "bandwidth_type": "share",
    "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
    "charge_mode": "bandwidth",
    "enable_bandwidth_rules": false,
    "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
    "name": "bandwidth123",
    "publicip_info": [
      {
        "ip_version": 4,
        "publicip_address": "::ffff:192.168.89.9",
        "publicip_id": "d91b0028-6f6b-4478-808a-297b75b6812a",
        "publicip_type": "5_dualStack"
      },
      {
        "ip_version": 4,
        "publicip_address": "99.xx.xx.82",
        "publicip_id": "1d184b2c-4ec9-49b5-a3f9-27600a76ba3f",
        "publicip_type": "5_bgp"
      }
    ],
    "rule_quota": 0,
    "share_type": "WHOLE",
    "size": 10,
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
