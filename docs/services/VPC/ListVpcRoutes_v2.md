# ListVpcRoutes

查询提交请求的租户的所有路由列表，并根据过滤条件进行过滤。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/vpc/routes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --destination
    optional    string    query    按照路由目的地址CIDR过滤查询
  --id
    optional    string    query    按照routes_id过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --tenant_id
    optional    string    query    按照项目ID过滤查询
  --type
    optional    string    query    功能说明：按照路由类型过滤查询
    
    取值范围：peering
  --vpc_id
    optional    string    query    按照vpc_id过滤查询
```

## 请求示例

1. 执行 `hcloud VPC ListVpcRoutes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListVpcRoutes/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "destination": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "tenant_id": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC ListVpcRoutes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routes.[N].id
    string    路由ID
  routes.[N].destination
    string    路由目的地址CIDR，如192.168.200.0/24。
  routes.[N].nexthop
    string    功能说明：路由下一跳
    取值范围：如果type为peering类型，则nexthop为peering的ID
  routes.[N].type
    string    功能说明：路由类型
    取值范围：peering
  routes.[N].vpc_id
    string    请求添加路由的VPC ID
  routes.[N].tenant_id
    string    项目ID
  routes_links.[N].href
    string    API链接
  routes_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routes": [
    {
      "destination": "192.168.200.0/24",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
      "nexthop": "60c809cb-6731-45d0-ace8-3bf5626421a9",
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "type": "peering",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
