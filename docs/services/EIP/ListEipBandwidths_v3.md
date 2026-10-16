# ListEipBandwidths

查询带宽列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip-bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state
    optional    string    query    - 功能说明：根据宽带状态过滤
  --bandwidth_type
    optional    string    query    - 功能说明：带宽类型，共享带宽默认为share。
    - 取值范围：share，bgp，telcom，sbgp等。
      - share：共享带宽
      - bgp：动态bgp
      - telcom ：联通
      - sbgp：静态bgp
  --billing_info
    optional    string    query    - 功能说明：根据计费信息过滤
  --charge_mode
    optional    string    query    - 功能说明：按流量计费,按带宽计费还是按增强型95计费
    - 取值范围：bandwidth（按带宽计费），traffic（按流量计费），95peak_plus（按增强型95计费），不返回或者为空时表示是bandwidth
    - 约束：只有共享带宽支持95peak_plus（按增强型95计费），按增强型95计费时需要指定保底百分比，默认是20%
  --enable_bandwidth_rules
    optional    string    query    - 功能说明：根据是否带宽分组使能过滤
    - 取值范围：true、false
  --fields
    optional    array<string>    query    display in the form "fields=id&fields=name&..."
     Supported fields：id/name/tenant_id/size/ratio_95peak_plus/ingress_size/bandwidth_type/admin_state/billing_info/charge_mode/type/publicip_info/enable_bandwidth_rules/rule_quota/bandwidth_rules/public_border_group/created_at/updated_at/lock_infos
  --id
    optional    string    query    - 功能说明：带宽唯一标识
  --ingress_size
    optional    string    query    - 功能说明：根据入云大小过滤
  --limit
    optional    string    query    - 功能说明：每页返回的个数
    - 取值范围：取值范围：1~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    - 功能说明：分页查询起始的资源ID，为空时为查询第一页
  --name
    optional    string    query    - 功能说明：宽带名称，按照宽带名称过滤
  --name_like
    optional    string    query    - 功能说明：根据宽带名称模糊查询过滤
  --public_border_group
    optional    string    query    - 功能说明：根据站点信息过滤
  --rule_quota
    optional    integer    query    - 功能说明：根据规则数值过滤
  --size
    optional    string    query    - 功能说明：带宽大小。共享带宽的大小有最小值限制，默认为5M，可能因局点不同而不同。
    - 取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
      调整带宽时的最小单位会根据带宽范围不同存在差异。
    - 小于等于300Mbit/s：默认最小单位为1Mbit/s。
    - 300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
    - 大于1000Mbit/s：默认最小单位为500Mbit/s。
  --tags
    optional    string    query    - 功能说明：根据标签过滤
  --tenant_id
    optional    string    query    - 功能说明：根据tenant_id过滤
  --type
    optional    string    query    - 功能说明：带宽类型，标识是否是共享带宽
    - 取值范围：WHOLE，PER。
      - WHOLE表示共享带宽
      - PER表示独享带宽
```

## 请求示例

1. 执行 `hcloud EIP ListEipBandwidths/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListEipBandwidths/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state": "value",
    "bandwidth_type": "value",
    "billing_info": "value",
    "charge_mode": "value",
    "enable_bandwidth_rules": "value",
    "fields": [
      "value1"
    ],
    "id": "value",
    "ingress_size": "value",
    "limit": "value",
    "marker": "value",
    "name": "value",
    "name_like": "value",
    "public_border_group": "value",
    "rule_quota": 1,
    "size": "value",
    "tags": "value",
    "tenant_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud EIP ListEipBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eip_bandwidths.[N].admin_state
    string    - 功能说明：带宽状态
    - 取值范围：normal，freezed
  eip_bandwidths.[N].ingress_size
    integer    - 功能说明：入网大小，单位Mbit/s
  eip_bandwidths.[N].rule_quota
    integer    - 功能说明：规则数值，最低阈值可调节
  eip_bandwidths.[N].ratio_95peak_plus
    integer    - 功能说明：增强型95带宽保底率，最低保底率为20
  eip_bandwidths.[N].enable_bandwidth_rules
    boolean    - 功能说明：带宽分组使能，表明开启带宽分组限速功能。
  eip_bandwidths.[N].bandwidth_rules.[N].id
    string    - 功能说明：带宽规则ID
  eip_bandwidths.[N].bandwidth_rules.[N].name
    string    - 功能说明：带宽规则名称
  eip_bandwidths.[N].bandwidth_rules.[N].admin_state_up
    boolean    - 功能说明：配置状态，为False时配置不生效。
  eip_bandwidths.[N].bandwidth_rules.[N].egress_size
    integer    - 功能说明：出网带宽最大值，单位Mbps
    - 取值范围[0,n]，其中n为所属带宽的带宽大小（size字段）。0表示设置为最大带宽
  eip_bandwidths.[N].bandwidth_rules.[N].egress_guarented_size
    integer    - 功能说明：出网保障带宽大小，单位Mbps
    - 取值范围[0,x]，其中x为所属带宽剩余的保障额
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    - 功能说明：弹性公网IPV4或IPv6的公网地址
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    - 功能说明：带宽对应的弹性公网IPV4或IPv6的唯一标识
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_type
    string    - 功能说明：EIP的类型
    
    - [取值范围：5_bgp](tag:hk_g42,g42,hk_sbc,sbc)
    
    - [取值范围：5_chinamobile](tag:cmcc)
    
    - [取值范围：5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）](tag:dt)
    
    - [取值范围：
       - eu-de: 5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）、5_gray（Dedicated Load Balancer）
       - eu-nl: 5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）](tag:dt_test)
    - [取值范围：5_bgp（全动态BGP），5_sbgp（静态BGP），5_youxuanbgp（优选BGP）
       - 华南-广州：5_bgp、5_sbgp
       - 华东-上海一：5_bgp、5_sbgp
       - 华东-上海二：5_bgp、5_sbgp
       - 华北-北京一：5_bgp、5_sbgp
       - 中国-香港：5_bgp、5_youxuanbgp
       - 亚太-曼谷：5_bgp
       - 亚太-新加坡：5_bgp
       - 非洲-约翰内斯堡：5_bgp
       - 西南-贵阳一：5_sbgp
       - 华北-北京四：5_bgp、5_sbgp
       - 拉美-圣地亚哥：5_bgp
       - 拉美-圣保罗一：5_bgp
       - 拉美-墨西哥城一：5_bgp
       - 拉美-布宜诺斯艾利一：5_bgp
       - 拉美-利马一：5_bgp
       - 拉美-圣地亚哥二： 5_bgp
     ](tag:hws,hws_hk)
     - 约束：
        - 必须是系统具体支持的类型。
        - publicip_id为IPv4端口，所以["publicip_type"](tag:cmcc,ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,hws_hk,hws_ocb,ocb,tlf,tm,hk_g42,g42,hk_sbc,sbc)["type"](tag:hws)字段未给定时，默认为[5_bgp](tag:ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,g42,hk_g42,hk_sbc,hws,hws_hk,hws_ocb,mix,ocb,sbc,tlf,tm)[5_chinamobile](tag:cmcc)。
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    - 功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    - 功能说明：IP版本信息
    - 取值范围：
     4：IPv4；
     6：IPv6
  eip_bandwidths.[N].public_border_group
    string    - 功能说明：带宽AZ属性，表征中心和边缘。中心带宽默认为center
  eip_bandwidths.[N].bandwidth_type
    string    - 功能说明：带宽类型，共享带宽默认为share。
    - 取值范围：share，bgp，telcom，sbgp等。
     share：共享带宽；
     bgp：动态bgp；
     telcom ：联通；
     sbgp：静态bgp。
  eip_bandwidths.[N].billinginfo
    string    - 功能说明：账单信息，
  eip_bandwidths.[N].id
    string    - 功能说明：带宽唯一标识
  eip_bandwidths.[N].name
    string    - 功能说明：带宽名称
    - 取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  eip_bandwidths.[N].publicip_info.[N].publicip_address
    string    - 功能说明：弹性公网IPV4或IPv6的公网地址
  eip_bandwidths.[N].publicip_info.[N].publicip_id
    string    - 功能说明：带宽对应的弹性公网IPV4或IPv6的唯一标识
  eip_bandwidths.[N].publicip_info.[N].publicip_type
    string    - 功能说明：EIP的类型
    
    - [取值范围：5_bgp](tag:hk_g42,g42,hk_sbc,sbc)
    
    - [取值范围：5_chinamobile](tag:cmcc)
    
    - [取值范围：5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）](tag:dt)
    
    - [取值范围：
       - eu-de: 5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）、5_gray（Dedicated Load Balancer）
       - eu-nl: 5_bgp（Dynamic BGP）、5_mainbgp（Mail BGP）](tag:dt_test)
    - [取值范围：5_bgp（全动态BGP），5_sbgp（静态BGP），5_youxuanbgp（优选BGP）
       - 华南-广州：5_bgp、5_sbgp
       - 华东-上海一：5_bgp、5_sbgp
       - 华东-上海二：5_bgp、5_sbgp
       - 华北-北京一：5_bgp、5_sbgp
       - 中国-香港：5_bgp、5_youxuanbgp
       - 亚太-曼谷：5_bgp
       - 亚太-新加坡：5_bgp
       - 非洲-约翰内斯堡：5_bgp
       - 西南-贵阳一：5_sbgp
       - 华北-北京四：5_bgp、5_sbgp
       - 拉美-圣地亚哥：5_bgp
       - 拉美-圣保罗一：5_bgp
       - 拉美-墨西哥城一：5_bgp
       - 拉美-布宜诺斯艾利一：5_bgp
       - 拉美-利马一：5_bgp
       - 拉美-圣地亚哥二： 5_bgp
     ](tag:hws,hws_hk)
     - 约束：
        - 必须是系统具体支持的类型。
        - publicip_id为IPv4端口，所以["publicip_type"](tag:cmcc,ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,hws_hk,hws_ocb,ocb,tlf,tm,hk_g42,g42,hk_sbc,sbc)["type"](tag:hws)字段未给定时，默认为[5_bgp](tag:ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,g42,hk_g42,hk_sbc,hws,hws_hk,hws_ocb,mix,ocb,sbc,tlf,tm)[5_chinamobile](tag:cmcc)。
  eip_bandwidths.[N].publicip_info.[N].publicipv6_address
    string    - 功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  eip_bandwidths.[N].publicip_info.[N].ip_version
    integer    - 功能说明：IP版本信息
    - 取值范围：
     4：IPv4；
     6：IPv6
  eip_bandwidths.[N].type
    string    - 功能说明：带宽类型，标识是否是共享带宽
    - 取值范围：WHOLE，PER。
     WHOLE表示共享带宽；PER表示独享带宽
  eip_bandwidths.[N].size
    integer    - 功能说明：带宽大小
    - 取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  eip_bandwidths.[N].tenant_id
    string    - 功能说明：用户所属项目ID
  eip_bandwidths.[N].tags.[N]
    array<string>    - 功能说明："公网EIP标签"
  eip_bandwidths.[N].created_at
    string    - 功能说明：资源创建时间，采用UTC时间，格式：YYYY-MM-DDTHH:MM:SS
  eip_bandwidths.[N].updated_at
    string    - 功能说明：资源更新时间，采用UTC时间，格式：YYYY-MM-DDTHH:MM:SS
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eip_bandwidths": [
    {
      "admin_state": "NORMAL",
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "created_at": "2023-05-17T02:06:49Z",
      "enable_bandwidth_rules": false,
      "id": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "ingress_size": 10,
      "name": "bandwidth-838f",
      "public_border_group": "center",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "10.83.15.65",
          "publicip_id": "e73fcc26-c009-4ea3-9b57-d546359bda38",
          "publicip_type": "5_bgp",
          "publicipv6_address": null
        }
      ],
      "ratio_95peak_plus": null,
      "rule_quota": 0,
      "size": 10,
      "tags": [],
      "tenant_id": "cb576f8cf0df40b8bb6cea0a1765c569",
      "type": "PER",
      "updated_at": "2023-05-17T02:06:49Z"
    }
  ],
  "page_info": [
    {
      "current_count": 1,
      "next_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "previous_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6"
    }
  ],
  "request_id": "4e5945ddd409f306b3cb4fd921a45390"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
