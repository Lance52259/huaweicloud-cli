# UpdateEnterpriseRouter

更新企业路由器基本信息。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/instances/{{er_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --instance.auto_accept_shared_attachments
    optional    boolean    body    是否自动接受共享连接创建，默认false不开启
  --instance.default_association_route_table_id
    optional    string    body    默认关联路由表ID
  --instance.default_propagation_route_table_id
    optional    string    body    默认传播路由表ID
  --instance.description
    optional    string    body    企业路由器实例描述信息
  --instance.enable_default_association
    optional    boolean    body    是否开启默认关联
  --instance.enable_default_propagation
    optional    boolean    body    是否开启默认传播
  --instance.name
    optional    string    body    企业路由器实例名称
```

## 请求示例

1. 执行 `hcloud ER UpdateEnterpriseRouter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateEnterpriseRouter --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance": {
      "auto_accept_shared_attachments": true,
      "default_association_route_table_id": "value",
      "default_propagation_route_table_id": "value",
      "description": "value",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "name": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ER UpdateEnterpriseRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": {
    "asn": 64512,
    "auto_accept_shared_attachments": false,
    "availability_zone_ids": [
      "az1"
    ],
    "created_at": "2019-09-06 02:11:13Z",
    "default_association_route_table_id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "default_propagation_route_table_id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "description": "this is my first enterprise router",
    "enable_default_association": true,
    "enable_default_propagation": true,
    "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "name": "my_er",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "pending",
    "updated_at": "2019-09-06 02:11:13Z"
  },
  "request_id": "14c2b814-99dc-939b-e81c-ae84c61ea3f7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
