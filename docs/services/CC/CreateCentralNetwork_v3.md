# CreateCentralNetwork

创建中心网络。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-networks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --central_network
    required    object    body    -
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
  --central_network.policy_document.er_instances.[N]
    optional    object    body    中心网络ER实例列表。
  --central_network.policy_document.er_instances.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.er_instances.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.er_instances.[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N]
    optional    object    body    中心网络平面列表。
  --central_network.policy_document.planes.[N].associate_er_tables.[N]
    optional    object    body    关联的中心网络ER实例列表。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_id
    optional    string    body    企业路由器的ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_table_id
    optional    string    body    企业路由器的路由表ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].project_id
    optional    string    body    实例所属项目ID。
  --central_network.policy_document.planes.[N].associate_er_tables.[N].region_id
    optional    string    body    RegionID。
  --central_network.policy_document.planes.[N].custom_er_connections.[N]
    optional    object    body    自定义中心网络的ER实例的连接。
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N]
    optional    object    body    -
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
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N]
    optional    object    body    当自动连接所有ER实例时，排除中心网络的ER实例的连接。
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

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCentralNetwork/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetwork/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
