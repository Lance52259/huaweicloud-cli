# ShowPeerLink

查询指定接入网关的指定的关联连接(peer link)详情

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links/{{peer_link_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_dc_gateway_id
    required    string    path    全域接入网关ID
  --peer_link_id
    required    string    path    全域接入网关对等体
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    显示字段列表
```

## 请求示例

1. 执行 `hcloud DC ShowPeerLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ShowPeerLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "global_dc_gateway_id": "value",
    "peer_link_id": "value",
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ShowPeerLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  peer_link
    string    -
  peer_link.bandwidth_info
    string    -
  peer_link.bandwidth_info.bandwidth_size
    integer    带宽值
  peer_link.bandwidth_info.gcb_id
    string    购买全域互连带宽包ID
  peer_link.create_owner
    string    创建归属服务名
    - cc 云连接
    - dc 云专线
  peer_link.created_time
    string    创建时间。
  peer_link.description
    string    描述信息
  peer_link.global_dc_gateway_id
    string    对应的专线全域接入网关ID
  peer_link.id
    string    peer link ID。
  peer_link.instance_id
    string    实例ID
  peer_link.name
    string    专线内部连接(peer link)名字
  peer_link.peer_site
    string    -
  peer_link.peer_site.gateway_id
    string    对端网关的ID
  peer_link.peer_site.link_id
    string    对端网关连接的ID(如：对端为ER时为attachment ID,对端为GDGW时为对端的PeerLink Id
  peer_link.peer_site.project_id
    string    对等体站点的项目ID
  peer_link.peer_site.region_id
    string    对端网关所在的Region
  peer_link.peer_site.site_code
    string    专线全域接入网关对应的站点位置
  peer_link.peer_site.type
    string    对等体的类型
    - ER 企业路由器
    - GDGW 全域接入网关
  peer_link.reason
    string    失败原因
  peer_link.status
    string    -
  peer_link.tenant_id
    string    租户项目ID
  peer_link.updated_time
    string    更新时间。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "peer_link": {
    "bandwidth_info": {
      "bandwidth_size": 0,
      "gcb_id": "string"
    },
    "create_owner": "string",
    "created_time": "string",
    "description": "到北京4的peer",
    "global_dc_gateway_id": "f7b10579-74ee-4bb7-b2e2-74bfae081efd",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "instance_id": "0851a5e0-6623-42c2-bb02-b8956e313dd8",
    "name": "peer_to_BJ4",
    "peer_site": {
      "gateway_id": "string",
      "link_id": "string",
      "project_id": "cn-north4",
      "region_id": "cn-north4",
      "site_code": "area-subArea-city",
      "type": "ER"
    },
    "reason": "global-dc-gateway-to-bj-region",
    "status": "ACTIVE",
    "tenant_id": "cef6293371db41929ffd7459d5fd6e01",
    "updated_time": "string"
  },
  "request_id": "e09daf2d-7689-4815-812e-bd9e12a53906"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
