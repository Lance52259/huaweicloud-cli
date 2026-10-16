# ListEffectiveRoutes

查询有效的路由列表，支持分页查询能力

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/routes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --route_table_id
    required    string    path    路由表ID
  --destination.[N]
    optional    array<string>    query    路由目的地址
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_type.[N]
    optional    array<string>    query    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
```

## 请求示例

1. 执行 `hcloud ER ListEffectiveRoutes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListEffectiveRoutes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "route_table_id": "value"
  },
  "query": {
    "destination.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "resource_type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListEffectiveRoutes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
