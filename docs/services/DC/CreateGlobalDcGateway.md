# CreateGlobalDcGateway

创建专线全域接入网关实例(global-dc-gateway)，用于接入全球的ER实例

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/global-dc-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_dc_gateway.name
    required    string    body    global-dc-gateway名字。
  --global_dc_gateway.address_family
    optional    string    body    网关的地址簇，IPv4或者ipv6和IPv4双栈
    - ipv4
    - dual
  --global_dc_gateway.bgp_asn
    optional    integer    body    global-dc-gateway对应的ASN号
  --global_dc_gateway.description
    optional    string    body    描述信息。
  --global_dc_gateway.enterprise_project_id
    optional    string    body    global-dc-gateway所属的企业项目ID。
  --global_dc_gateway.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --global_dc_gateway.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --global_dc_gateway.tenant_id
    optional    string    body    项目ID。
```

## 请求示例

1. 执行 `hcloud DC CreateGlobalDcGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateGlobalDcGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "global_dc_gateway": {
      "address_family": "value",
      "bgp_asn": 1,
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tenant_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreateGlobalDcGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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
  global_dc_gateway.location_name
    string    DGW创建网关设备归属的位置
  global_dc_gateway.name
    string    global-dc-gateway名字。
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
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_dc_gateway": {
    "address_family": "ipv4",
    "admin_state_up": true,
    "available_peer_link_count": "5",
    "bgp_asn": "65001",
    "created_time": "2022-04-27T01:54:50.632Z",
    "current_peer_link_count": "2",
    "description": "global-dc-gateway-to-bj-region",
    "enterprise_project_id": "3cc6930f-f1d1-4172-a572-336eac9d2689",
    "global_center_network_id": "9ee69ef0-f1d1-4172-a572-336eac9d2689",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "location_name": "北京-中金",
    "name": "global-dc-gateway-name",
    "region_id": "cn-north4",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "cef6293371db41929ffd7459d5fd6e01"
  },
  "request_id": "ab25f4f5-46a6-4f2b-aaef-7510f0f06da2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
