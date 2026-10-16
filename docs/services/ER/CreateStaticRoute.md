# CreateStaticRoute

创建静态路由

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/static-routes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --route_table_id
    required    string    path    路由表ID
  --route.destination
    required    string    body    路由目的地址
  --route.attachment_id
    optional    string    body    路由下一跳指向的连接ID
  --route.description
    optional    string    body    路由描述信息
  --route.is_blackhole
    optional    boolean    body    是否为黑洞路由，默认为false
```

## 请求示例

1. 执行 `hcloud ER CreateStaticRoute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateStaticRoute --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "route": {
      "attachment_id": "value",
      "description": "value",
      "destination": "value",
      "is_blackhole": true
    }
  },
  "path": {
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER CreateStaticRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route": {
    "attachments": [
      {
        "attachment_id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
        "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
        "resource_type": "vpc"
      }
    ],
    "created_at": "2020-03-11T15:13:31Z",
    "destination": "192.168.0.0/16",
    "id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
    "is_blackhole": false,
    "route_table_id": "0d1748a0-5188-11e5-b86f-a51b5f125b84",
    "state": "pending",
    "type": "static",
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
