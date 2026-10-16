# ShowStaticRoute

查询静态路由详情

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/static-routes/{{route_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
