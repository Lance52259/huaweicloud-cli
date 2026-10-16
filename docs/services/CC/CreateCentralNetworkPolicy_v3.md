# CreateCentralNetworkPolicy

创建一份只读的中心网络的策略。如果您有策略文档内容改动，需要基于此版本重新创建一个新版本的策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --central_network_policy_document.default_plane
    required    string    body    中心网络默认平面的名称。
  --central_network_policy_document.planes.[N].name
    required    string    body    实例名称。
  --central_network_policy_document.er_instances.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network_policy_document.er_instances.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network_policy_document.er_instances.[N].region_id
    optional    string    body    RegionID。
  --central_network_policy_document.planes.[N].associate_er_tables.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network_policy_document.planes.[N].associate_er_tables.[N].enterprise_router_table_id
    optional    string    body    企业路由器的路由表ID。
  --central_network_policy_document.planes.[N].associate_er_tables.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network_policy_document.planes.[N].associate_er_tables.[N].region_id
    optional    string    body    RegionID。
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_table_id
    optional    string    body    企业路由器的路由表ID。
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].region_id
    optional    string    body    RegionID。
  --central_network_policy_document.planes.[N].custom_er_connections.[N].index
    optional    integer    body    多连接index编码。
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].region_id
    optional    string    body    RegionID。
  --central_network_policy_document.planes.[N].is_full_mesh
    optional    boolean    body    是否全连接。
```

## 请求示例

1. 执行 `hcloud CC CreateCentralNetworkPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "central_network_policy_document": {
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
          "is_full_mesh": true,
          "name": "value"
        }
      ]
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "central_network_policy": {
    "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "created_at": "2023-10-09T06:22:40.857Z",
    "document": {
      "default_plane": "default-plane",
      "er_instances": [
        {
          "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
          "project_id": "XXX",
          "region_id": "region-abc"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
              "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
              "project_id": "XXX",
              "region_id": "region-abc"
            }
          ],
          "name": "default-plane"
        }
      ]
    },
    "document_template_version": "2022.08.30",
    "domain_id": "XXX",
    "id": "f03478aa-3975-4ca7-9fb2-b49428a01636",
    "is_applied": true,
    "state": "AVAILABLE",
    "version": 1
  },
  "request_id": "76bfd2b0d492d0e479fbbd3981869c12"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
