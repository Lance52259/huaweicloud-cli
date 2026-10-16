# UpdateRouteTable

更新路由表基本信息，如名称，描述等。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --route_table_id
    required    string    path    路由表ID
  --route_table.description
    optional    string    body    路由器表描述信息
  --route_table.name
    optional    string    body    路由器表名称
```

## 请求示例

1. 执行 `hcloud ER UpdateRouteTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateRouteTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "route_table": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER UpdateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_table": {
    "created_at": "2020-03-11T15:13:31Z",
    "id": "4ab54142-7c92-48ad-8288-77727a231052",
    "is_default_association": false,
    "is_default_propagation": false,
    "name": "new-rtb",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
