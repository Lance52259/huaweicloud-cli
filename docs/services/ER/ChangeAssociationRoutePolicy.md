# ChangeAssociationRoutePolicy

修改关联的路由策略

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/associations/{{association_id}}/change-route-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --association_id
    required    string    path    关联ID
  --er_id
    required    string    path    企业路由器实例ID
  --route_table_id
    required    string    path    路由表ID
  --route_policy.export_policy_id
    optional    string    body    出方向Ipv4协议路由策略id
```

## 请求示例

1. 执行 `hcloud ER ChangeAssociationRoutePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ChangeAssociationRoutePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "route_policy": {
      "export_policy_id": "value"
    }
  },
  "path": {
    "association_id": "value",
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER ChangeAssociationRoutePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "association": {
    "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
    "created_at": "2020-03-11T15:13:31",
    "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
    "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
    "resource_type": "peering",
    "route_policy": {
      "export_route_policy_id": "c097c4af-a122-4cee-af50-e4052b7bf8d5"
    },
    "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
