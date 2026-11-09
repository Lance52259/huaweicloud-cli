# ShowStaticRoute

查询静态路由详情

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/static-routes/{{route_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --route_id
    required    string    path    路由ID
  --route_table_id
    required    string    path    路由表ID
```

## 请求示例

```bash
hcloud ER ShowStaticRoute --cli-profile=profileName --project_id=value --route_id=value --route_table_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  route.id
    string    路由id
  route.type
    string    路由类型
  route.state
    string    路由状态
  route.is_blackhole
    boolean    是否为黑洞路由
  route.destination
    string    路由目的地址
  route.attachments.[N].resource_id
    string    连接关联的资源ID
  route.attachments.[N].resource_type
    string    连接关联的资源类型:
    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
  route.attachments.[N].attachment_id
    string    连接ID
  route.route_table_id
    string    路由表id
  route.created_at
    string    创建时间
  route.updated_at
    string    更新时间
  route.description
    string    路由描述信息
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route": {
    "attachments": [
      {
        "attachment_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
        "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
        "resource_type": "VPC"
      }
    ],
    "created_at": "2020-03-11T15:13:31",
    "destination": "192.168.0.0/16",
    "id": "19d334b7-78c1-4e0e-ba29-b797e641e23c",
    "is_blackhole": false,
    "route_table_id": "19d334b7-78c1-4e0e-ba29-b797e641e23c",
    "state": "pending",
    "type": "static",
    "updated_at": "2020-03-11T15:13:31"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
