# ShowBandwidthRule

查询在指定带宽实例下的带宽分组规则。

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules/{{bandwidth_rules_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    带宽唯一标识
  --bandwidth_rules_id
    required    string    path    带宽规则唯一标识
  --fields
    optional    string    query    - 功能说明：查询字段，形式为\"fields=id&fields=name&...\"
    - 支持字段：id/name/egress_size/egress_guarented_size/ingress_size/ingress_guarented_size/admin_state_up"
```

## 请求示例

```bash
hcloud EIP ShowBandwidthRule/v3 --cli-profile=profileName --project_id=value --bandwidth_id=value --bandwidth_rules_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth_rule.id
    string    - 功能说明：带宽规则ID
  bandwidth_rule.name
    string    - 功能说明：带宽规则名称
  bandwidth_rule.admin_state_up
    boolean    - 功能说明：配置状态，为False时配置不生效。
  bandwidth_rule.egress_size
    integer    - 功能说明：出网带宽最大值，单位M bps。
    - 取值范围：[0,n]，其中n为所属带宽的带宽大小（size字段）。0表示设置为最大带宽
  bandwidth_rule.egress_guarented_size
    integer    - 功能说明：出网保障带宽大小，单位M bps。取值范围[0,x]，其中x为所属带宽剩余的保障额
  bandwidth_rule.publicip_info.[N].publicip_id
    string    公网IP ID
  bandwidth_rule.publicip_info.[N].publicip_address
    string    公网IP地址。IPv6时为IPv6地址对应的IPv4地址。
  bandwidth_rule.publicip_info.[N].publicipv6_address
    string    IPv4时无此字段
  bandwidth_rule.publicip_info.[N].publicip_type
    string    公网IP所在网络
  bandwidth_rule.publicip_info.[N].ip_version
    integer    IP版本
  bandwidth_rule.bandwidthId
    string    - 功能说明：带宽Id
  bandwidth_rule.description
    string    - 功能说明：描述
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_rule": {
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
  "request_id": "dd5d37aa-b3c3-4e8a-934f-c8f73c83eb56"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
