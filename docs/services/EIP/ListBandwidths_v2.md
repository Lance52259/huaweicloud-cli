# ListBandwidths

查询带宽列表。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的虚拟私有云。
     取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。若需要查询当前用户所有企业项目绑定的虚拟私有云，请传参all_granted_eps。
  --limit
    optional    integer    query    功能说明：每页返回的个数
     取值范围：0~intmax
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id，为空时为查询第一页
  --share_type
    optional    string    query    功能说明：带宽类型，标识是否是共享带宽
    取值范围：WHOLE，PER
    WHOLE表示共享带宽；PER，表示独享带宽
```

## 请求示例

1. 执行 `hcloud EIP ListBandwidths/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListBandwidths/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "share_type": "value"
  }
}
```

```bash
hcloud EIP ListBandwidths/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidths.[N].bandwidth_type
    string    功能说明：带宽类型，共享带宽默认为share。
     取值范围：share，bgp，telcom，sbgp等。
     share：共享带宽
     bgp：动态bgp
     telcom ：联通
     sbgp：静态bgp
  bandwidths.[N].billing_info
    string    功能说明：账单信息
     如果billinginfo不为空，说明是包周期的带宽
  bandwidths.[N].charge_mode
    string    功能说明：按流量计费,按带宽计费还是按增强型95计费。
     取值范围：bandwidth，traffic，95peak_plus(按增强型95计费)不返回或者为空时表示是bandwidth。
     约束：只有共享带宽支持95peak_plus（按增强型95计费），按增强型95计费时需要指定保底百分比，默认是20%。
  bandwidths.[N].id
    string    功能说明：带宽唯一标识
  bandwidths.[N].name
    string    功能说明：带宽名称
     取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  bandwidths.[N].publicip_info.[N].publicip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  bandwidths.[N].publicip_info.[N].publicip_id
    string    功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidths.[N].publicip_info.[N].publicip_type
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
  bandwidths.[N].publicip_info.[N].publicipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidths.[N].publicip_info.[N].ip_version
    integer    IP版本信息
     取值范围：
     4：IPv4
     6：IPv6
  bandwidths.[N].share_type
    string    功能说明：带宽类型，标识是否是共享带宽
     取值范围：WHOLE，PER
     WHOLE表示共享带宽；PER，表示独享带宽
  bandwidths.[N].size
    integer    功能说明：带宽大小
     取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  bandwidths.[N].tenant_id
    string    功能说明：用户所属租户ID
  bandwidths.[N].enterprise_project_id
    string    企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
     创建带宽时，给带宽绑定企业项目ID。
  bandwidths.[N].status
    string    功能说明：带宽的状态
     取值范围：
     FREEZED：冻结
     NORMAL：正常
  bandwidths.[N].enable_bandwidth_rules
    boolean    功能说明：是否开启企业级qos，仅共享带宽支持开启。（该字段仅在上海1局点返回）
  bandwidths.[N].rule_quota
    integer    功能说明：带宽支持的最大分组规则数。（该字段仅在上海1局点返回）
  bandwidths.[N].bandwidth_rules.[N].id
    string    带宽规则ID
  bandwidths.[N].bandwidth_rules.[N].name
    string    带宽规则名称
  bandwidths.[N].bandwidth_rules.[N].admin_state_up
    boolean    配置状态，为False时配置不生效。
  bandwidths.[N].bandwidth_rules.[N].egress_size
    integer    出网带宽最大值，单位M bps。取值范围[0,n]，其中n为所属带宽的带宽大小（size字段）。0表示设置为最大带宽。
  bandwidths.[N].bandwidth_rules.[N].egress_guarented_size
    integer    出网保障带宽大小，单位M bps。取值范围[0,x]，其中x为所属带宽剩余的保障额。
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_type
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
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    IP版本信息
     取值范围：
     4：IPv4
     6：IPv6
  bandwidths.[N].created_at
    string    功能说明：资源创建时间，UTC时间
     格式： yyyy-MM-ddTHH:mm:ss
  bandwidths.[N].updated_at
    string    功能说明：资源更新时间，UTC时间
     格式： yyyy-MM-ddTHH:mm:ss
  bandwidths.[N].public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：共享带宽只能绑定与该字段相同的publicip
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidths": [
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "a79fd11a-047b-4f5b-8f12-99c178cc780a",
      "name": "ddddd",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.10",
          "publicip_id": "80d5b82e-43b9-4f82-809a-37bec5793bd4",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 5,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
      "name": "22212",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.9",
          "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 6,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "f54e0df7-422d-4ab6-8d65-fd436151479c",
      "name": "2222",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.13",
          "publicip_id": "4ca21961-8e52-4ff4-b9c5-af2dcc2c7b50",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 5,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
