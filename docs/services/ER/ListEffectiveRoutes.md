# ListEffectiveRoutes

查询有效的路由列表，支持分页查询能力

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/routes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --route_table_id
    required    string    path    路由表ID
  --destination
    optional    array    query    路由目的地址
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_type
    optional    array    query    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ListEffectiveRoutes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListEffectiveRoutes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "route_table_id": "value"
  },
  "query": {
    "destination": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER ListEffectiveRoutes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routes.[N].route_id
    string    路由ID
  routes.[N].destination
    string    路由目的地
  routes.[N].next_hops.[N].resource_id
    string    连接关联的资源ID
  routes.[N].next_hops.[N].resource_type
    string    连接关联的资源类型:
    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
  routes.[N].next_hops.[N].attachment_id
    string    连接ID
  routes.[N].is_blackhole
    boolean    是否黑洞路由
  routes.[N].route_type
    string    路由类型
  routes.[N].description
    string    路由描述信息
  request_id
    string    请求ID
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页
  page_info.current_count
    integer    当前列表中资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "routes": [
    {
      "destination": "192.168.0.0/16",
      "is_blackhole": false,
      "next_hops": [
        {
          "attachment_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
          "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
          "resource_type": "vpc"
        }
      ],
      "route_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
      "route_type": "static"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
