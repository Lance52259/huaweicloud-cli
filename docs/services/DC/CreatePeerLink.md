# CreatePeerLink

创建专线全域接入网关的关联连接peer-link对象，用于连接企业路由器或者其他接入网关

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_dc_gateway_id
    required    string    path    全域接入网关ID
  --peer_link.name
    required    string    body    关联连接的名字
  --peer_link.peer_site.gateway_id
    required    string    body    接入网关连接对端的实例(当前ER实例)ID
  --peer_link.peer_site.project_id
    required    string    body    对端实例(ER实例)归属的项目ID
  --peer_link.peer_site.region_id
    required    string    body    归属的区域ID
  --peer_link.description
    optional    string    body    描述信息
```

## 请求示例

1. 执行 `hcloud DC CreatePeerLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreatePeerLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "peer_link": {
      "description": "value",
      "name": "value",
      "peer_site": {
        "gateway_id": "value",
        "project_id": "value",
        "region_id": "value"
      }
    }
  },
  "path": {
    "global_dc_gateway_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreatePeerLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  peer_link
    string    -
  peer_link.bandwidth_info
    string    -
  peer_link.bandwidth_info.bandwidth_size
    integer    带宽值
  peer_link.bandwidth_info.gcb_id
    string    带宽包ID
  peer_link.created_time
    string    创建时间
  peer_link.description
    string    描述信息
  peer_link.global_dc_gateway_id
    string    全域接入网关ID
  peer_link.id
    string    专线对等连接
  peer_link.instance_id
    string    专线对等连接实例ID
  peer_link.name
    string    名称
  peer_link.peer_site
    string    -
  peer_link.peer_site.gateway_id
    string    全域接入网关ID
  peer_link.peer_site.link_id
    string    连接ID
  peer_link.peer_site.project_id
    string    项目ID
  peer_link.peer_site.region_id
    string    局点ID
  peer_link.peer_site.site_code
    string    网点编码
  peer_link.peer_site.type
    string    连接类型
  peer_link.reason
    string    失败原因
  peer_link.status
    string    '状态信息'
    - ACTIVE 正常
    - ERROR 异常
  peer_link.tenant_id
    string    租户ID
  peer_link.updated_time
    string    更新时间
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "peer_link": {
    "bandwidth_info": {
      "bandwidth_size": 0,
      "gcb_id": "string"
    },
    "created_time": "string",
    "description": "string",
    "global_dc_gateway_id": "string",
    "id": "string",
    "instance_id": "string",
    "name": "string",
    "peer_site": {
      "gateway_id": "string",
      "link_id": "string",
      "project_id": "string",
      "region_id": "string",
      "site_code": "string",
      "type": "string"
    },
    "reason": "string",
    "status": "string",
    "tenant_id": "string",
    "updated_time": "string"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
