# ChangeAssociationRoutePolicy

修改关联的路由策略

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/associations/{{association_id}}/change-route-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ER ChangeAssociationRoutePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ChangeAssociationRoutePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "route_policy": {
      "export_policy_id": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER ChangeAssociationRoutePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  association.id
    string    关联唯一标识
  association.route_table_id
    string    路由表唯一标识
  association.attachment_id
    string    连接唯一标识
  association.resource_type
    string    连接的类型
  association.resource_id
    string    连接的资源唯一标识
  association.state
    string    状态
  association.created_at
    string    资源创建时间
     采用UTC时间
     格式：YYYY-MM-DDTHH:MM:SS
  association.updated_at
    string    资源更新时间
     采用UTC时间
     格式：YYYY-MM-DDTHH:MM:SS
  association.route_policy.export_policy_id
    string    出方向Ipv4协议路由策略id
  request_id
    string    请求ID
```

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
