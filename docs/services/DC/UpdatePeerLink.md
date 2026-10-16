# UpdatePeerLink

更新接入网关与ER对接的关联连接peer-link

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links/{{peer_link_id}}`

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
  --peer_link.description
    optional    string    body    描述信息
  --peer_link.name
    optional    string    body    接入网关关联连接的名字
```

## 请求示例

1. 执行 `hcloud DC UpdatePeerLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdatePeerLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "peer_link": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "global_dc_gateway_id": "value",
    "peer_link_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC UpdatePeerLink --cli-profile=profileName --cli-jsonInput=request.json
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
    string    带宽包ID
  peer_link.created_time
    string    创建时间
  peer_link.description
    string    关联连接的描述信息
  peer_link.global_dc_gateway_id
    string    关联连接归属的接入网关ID
  peer_link.id
    string    关联连接的ID
  peer_link.name
    string    关联连接的名字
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
    string    关联连接的状态
  peer_link.tenant_id
    string    关联连接归属的租户ID
  peer_link.updated_time
    string    更新时间
  request_id
    string    请求ID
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
    "created_time": "string",
    "description": "string",
    "global_dc_gateway_id": "string",
    "id": "string",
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
