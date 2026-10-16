# ListBandwidthRule

查询租户在指定带宽实例的所有带宽分组规则。

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    带宽唯一标识
  --admin_state_up
    optional    string    query    - 功能说明："根据admin_state_up过滤"
  --egress_guarented_size
    optional    string    query    - 功能说明："根据egress_guarented_size过滤"
  --egress_size
    optional    string    query    - 功能说明："根据egress_size过滤"
  --fields
    optional    string    query    - 功能说明：查询字段，形式为\"fields=id&fields=name&...
    - 支持字段：id/name/egress_size/egress_guarented_size/ingress_size/ingress_guarented_size/admin_state_up
  --id
    optional    string    query    - 功能说明："根据id过滤"
  --limit
    optional    integer    query    - 功能说明：每页返回的资源个数
    - 取值范围：1~2000
  --marker
    optional    string    query    - 功能说明：分页查询起始的资源ID，为空时为查询第一页
  --name
    optional    string    query    - 功能说明："根据name过滤"
  --sort_dir
    optional    string    query    - 功能说明：排序方向
    - 取值范围：asc、desc
  --sort_key
    optional    string    query    - 功能说明：排序字段，形式为\"sort_key=id
    - 支持字段：id/name/egress_size/egress_guarented_size"
```

## 请求示例

1. 执行 `hcloud EIP ListBandwidthRule/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListBandwidthRule/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  },
  "query": {
    "admin_state_up": "value",
    "egress_guarented_size": "value",
    "egress_size": "value",
    "fields": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud EIP ListBandwidthRule/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  bandwidth_rules.[N].id
    string    - 功能说明：带宽组规则唯一标识
  bandwidth_rules.[N].name
    string    - 功能说明：带宽规则名称
    - 取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  bandwidth_rules.[N].description
    string    - 功能说明：带宽规则说明
    - 取值范围：1-255个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  bandwidth_rules.[N].bandwidth_id
    string    - 功能说明：带宽唯一标识
  bandwidth_rules.[N].admin_state_up
    boolean    - 功能说明：配置状态，为False时配置不生效。
  bandwidth_rules.[N].egress_size
    integer    - 功能说明：出网带宽最大值，单位M bps
    - 取值范围[0,n]，其中n为所属带宽的带宽大小（size字段）。0表示设置为最大带宽。
  bandwidth_rules.[N].egress_guarented_size
    integer    - 功能说明：出网保底带宽大小,单位M bps。
    - 取值范围[0,x]，其中x为所属带宽剩余的保障额。
  bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    - 功能说明：弹性公网IP或者IPv6端口的地址
  bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    - 功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidth_rules.[N].publicip_info.[N].publicip_type
    string    - 功能说明：弹性公网IP的类型
    
    - [取值范围：5_bgp](tag:hk_g42,g42,hk_sbc,sbc,srg)
    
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
     - 约束与限制：
        - 必须是系统具体支持的类型。
        - publicip_id为IPv4端口，所以["publicip_type"](tag:cmcc,ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,hws_hk,hws_ocb,ocb,tlf,tm,hk_g42,g42,hk_sbc,sbc)["type"](tag:hws,srg)字段未给定时，默认为[5_bgp](tag:ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,g42,hk_g42,hk_sbc,hws,srg,hws_hk,hws_ocb,mix,ocb,sbc,tlf,tm)[5_chinamobile](tag:cmcc)。
  bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    - 功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    - IP版本信息
    - 取值范围：
      - 4：IPv4
      - 6：IPv6
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application/json-1": {
    "bandwidth_rules": [
      {
        "admin_state_up": true,
        "bandwidth_id": "065162a2-8166-4d0d-ab1e-4b8d192c330c",
        "description": null,
        "egress_guarented_size": 0,
        "egress_size": 0,
        "id": "063c367d-8480-4e5e-a80e-56adaccc030b",
        "name": "v3eip",
        "publicip_info": {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.9",
          "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
          "publicip_type": "5_bgp"
        }
      },
      {
        "admin_state_up": true,
        "bandwidth_id": "065162a2-8166-4d0d-ab1e-4b8d192c330c",
        "description": null,
        "egress_guarented_size": 0,
        "egress_size": 0,
        "id": "a79fd11a-047b-4f5b-8f12-99c178cc780a",
        "name": "222",
        "publicip_info": {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.13",
          "publicip_id": "4ca21961-8e52-4ff4-b9c5-af2dcc2c7b50",
          "publicip_type": "5_bgp"
        }
      }
    ],
    "page_info": {
      "current_count": 2,
      "next_marker": "1e323ebc-4fff-4cf7-ae3f-c4e2f2a46bad",
      "previous_marker": "11b1ef2d-1d62-4578-9e57-fd566b7a3eea"
    },
    "request_id": "dd5d37aa-b3c3-4e8a-934f-c8f73c83eb56"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
