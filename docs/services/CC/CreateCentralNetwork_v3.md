# CreateCentralNetwork

创建中心网络。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-networks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --central_network.name
    required    string    body    实例名称。
  --central_network.auto_associate_route_enabled
    optional    boolean    body    使能自动创建关联路由
  --central_network.auto_propagate_route_enabled
    optional    boolean    body    使能自动创建传播路由
  --central_network.description
    optional    string    body    实例描述。不支持 <>。
  --central_network.enterprise_project_id
    optional    string    body    实例所属企业项目ID。
  --central_network.policy_document.default_plane
    optional    string    body    中心网络默认平面的名称。
  --central_network.policy_document.er_instances.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.er_instances.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.er_instances.[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N]
    optional    array<object>%!(EXTRA string=string)    body    中心网络平面列表。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_table_id
    optional    string    body    企业路由器的路由表ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_table_id
    optional    string    body    企业路由器的路由表ID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].index
    optional    integer    body    多连接index编码。
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N].is_full_mesh
    optional    boolean    body    是否全连接。
  --central_network.tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --central_network.tags.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. 执行 `hcloud CC CreateCentralNetwork/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetwork/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "central_network": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "policy_document": {
        "default_plane": "value",
        "er_instances": [
          {
            "enterprise_router_id": "value",
            "project_id": "value",
            "region_id": "value"
          }
        ],
        "planes": [
          {
            "associate_er_tables": [
              {
                "enterprise_router_id": "value",
                "enterprise_router_table_id": "value",
                "project_id": "value",
                "region_id": "value"
              }
            ],
            "custom_er_connections": [
              {
                "connection": [
                  {
                    "enterprise_router_id": "value",
                    "enterprise_router_table_id": "value",
                    "project_id": "value",
                    "region_id": "value"
                  }
                ],
                "index": 1
              }
            ],
            "exclude_er_connections": [
              {
                "enterprise_router_id": "value",
                "project_id": "value",
                "region_id": "value"
              }
            ],
            "is_full_mesh": true
          }
        ]
      },
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "CREATING",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "e9837622a6d4f31e4417b5432f42fafe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
