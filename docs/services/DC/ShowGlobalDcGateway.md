# ShowGlobalDcGateway

查询专线全域接入网关实例详情信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_dc_gateway_id
    required    string    path    全域接入网关ID
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤资源实例
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
```

## 请求示例

1. 执行 `hcloud DC ShowGlobalDcGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ShowGlobalDcGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "global_dc_gateway_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "limit": 1
  }
}
```

```bash
hcloud DC ShowGlobalDcGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  global_dc_gateway
    string    -
  global_dc_gateway.address_family
    string    网关的地址簇，IPv4或者ipv6和IPv4双栈
    - ipv4
    - dual
  global_dc_gateway.admin_state_up
    boolean    该GDGW的管理状态，true为激活状态、false为冻结状态
  global_dc_gateway.available_peer_link_count
    integer    该全域接入网关上GDGW允许创建关联连接（PeerLink）的数量
  global_dc_gateway.bgp_asn
    integer    DGW对应BGP的ASN编号
  global_dc_gateway.created_time
    string    创建时间。
  global_dc_gateway.current_peer_link_count
    integer    全域接入网关(GDGW)上关联连接的数量，表示DGW挂载ER的数量
  global_dc_gateway.description
    string    描述信息
  global_dc_gateway.enterprise_project_id
    string    global-dc-gateway所属的企业项目ID。
  global_dc_gateway.global_center_network_id
    string    DGW加载的全球中心网络实例的ID
  global_dc_gateway.id
    string    专线全域接入网关（global-dc-gateway）ID
  global_dc_gateway.locales
    string    -
  global_dc_gateway.locales.en_us
    string    区域英文名称。
  global_dc_gateway.locales.zh_cn
    string    区域中文名称。
  global_dc_gateway.location_name
    string    DGW创建网关设备归属的位置
  global_dc_gateway.name
    string    global-dc-gateway名字。
  global_dc_gateway.reason
    string    失败原因
  global_dc_gateway.region_id
    string    DGW所属Region
  global_dc_gateway.status
    string    -
  global_dc_gateway.tags
    array    global-dc-gateway关联TAG。
  global_dc_gateway.tags.key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  global_dc_gateway.tags.value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  global_dc_gateway.tenant_id
    string    项目ID。
  global_dc_gateway.updated_time
    string    更新时间。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_dc_gateway": {
    "address_family": "ipv4",
    "admin_state_up": true,
    "available_peer_link_count": 5,
    "bgp_asn": "65001",
    "created_time": "2022-04-27T01:54:50.632Z",
    "current_peer_link_count": 2,
    "description": "global-dc-gateway-to-bj-region",
    "enterprise_project_id": "3cc6930f-f1d1-4172-a572-336eac9d2689",
    "global_center_network_id": "9ee69ef0-f1d1-4172-a572-336eac9d2689",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "locales": {
      "en_us": "hangzhou-Odin",
      "zh_cn": "杭州奥丁"
    },
    "location_name": "北京-中金",
    "name": "global-dc-gateway-name",
    "reason": "global-dc-gateway-to-bj-region",
    "region_id": "cn-north4",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "cef6293371db41929ffd7459d5fd6e01",
    "updated_time": "2022-04-28T01:54:50.632Z"
  },
  "request_id": "e09daf2d-7689-4815-812e-bd9e12a53906"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
