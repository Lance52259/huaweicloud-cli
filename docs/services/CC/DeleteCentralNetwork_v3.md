# DeleteCentralNetwork

删除中心网络，请先清除附件后再删除中心网络。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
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
```

## 请求示例

```bash
hcloud CC DeleteCentralNetwork/v3 --cli-profile=profileName --central_network_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network
    string    -
  central_network.id
    string    -
  central_network.name
    string    -
  central_network.description
    string    实例描述。不支持 <>。
  central_network.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network.domain_id
    string    -
  central_network.state
    string    -
  central_network.enterprise_project_id
    string    实例所属企业项目ID。
  central_network.tags
    array    实例标签。
  central_network.tags.key
    string    -
  central_network.tags.value
    string    -
  central_network.default_plane_id
    string    中心网络默认平面的ID。
  central_network.auto_associate_route_enabled
    boolean    使能自动创建关联路由
  central_network.auto_propagate_route_enabled
    boolean    使能自动创建传播路由
  central_network.connections
    array    中心网ER连接列表。
  central_network.connections.id
    string    -
  central_network.connections.plane_id
    string    中心网络平面ID。
  central_network.connections.global_connection_bandwidth_id
    string    全域互联带宽ID。
  central_network.connections.bandwidth_size
    string    -
  central_network.connections.connection_type
    string    -
  central_network.connections.index
    integer    多连接index编码。
  central_network.connections.connection_point_pair
    array    中心网络连接的两个端点定义，长度固定为2的数组。
  central_network.connections.connection_point_pair.id
    string    -
  central_network.connections.connection_point_pair.project_id
    string    -
  central_network.connections.connection_point_pair.region_id
    string    -
  central_network.connections.connection_point_pair.site_code
    string    -
  central_network.connections.connection_point_pair.instance_id
    string    连接点的实例ID。
  central_network.connections.connection_point_pair.parent_instance_id
    string    连接点的实例的父资源ID。
  central_network.connections.connection_point_pair.type
    string    -
  central_network.connections.state
    string    -
  central_network.er_instances
    array    中心网ER实例列表。
  central_network.er_instances.id
    string    -
  central_network.er_instances.enterprise_router_id
    string    企业路由器的ID。
  central_network.er_instances.project_id
    string    -
  central_network.er_instances.region_id
    string    -
  central_network.er_instances.asn
    integer    网络实例BGP协议的AS号。
  central_network.er_instances.site_code
    string    -
  central_network.planes
    array    中心网平面列表。
  central_network.planes.id
    string    -
  central_network.planes.name
    string    -
  central_network.planes.associate_er_tables
    array    关联的中心网络ER实例列表。
  central_network.planes.associate_er_tables.project_id
    string    -
  central_network.planes.associate_er_tables.region_id
    string    -
  central_network.planes.associate_er_tables.enterprise_router_id
    string    企业路由器的ID。
  central_network.planes.associate_er_tables.enterprise_router_table_id
    string    企业路由器的路由表ID。
  central_network.planes.custom_er_connections
    array    自定义中心网络的ER实例的连接。
  central_network.planes.custom_er_connections.index
    integer    多连接index编码。
  central_network.planes.custom_er_connections.connection
    string    -
  central_network.planes.custom_er_connections.connection.project_id
    string    -
  central_network.planes.custom_er_connections.connection.region_id
    string    -
  central_network.planes.custom_er_connections.connection.enterprise_router_id
    string    企业路由器的ID。
  central_network.planes.custom_er_connections.connection.enterprise_router_table_id
    string    企业路由器的路由表ID。
  central_network.planes.exclude_er_connections
    array    当自动连接所有ER实例时，排除中心网络的ER实例的连接。
  central_network.planes.exclude_er_connections.enterprise_router_id
    string    企业路由器的ID。
  central_network.planes.exclude_er_connections.project_id
    string    -
  central_network.planes.exclude_er_connections.region_id
    string    -
  central_network.planes.is_full_mesh
    boolean    是否全连接。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network": {
    "auto_associate_route_enabled": true,
    "auto_propagate_route_enabled": true,
    "connections": [
      {
        "bandwidth_size": 20,
        "connection_point_pair": [
          {
            "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "parent_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "project_id": "32f7402e18154ce5861c9989df956394",
            "region_id": "region-abc",
            "site_code": "site-abc",
            "type": "ER"
          }
        ],
        "connection_type": "ER-ER",
        "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "index": 1,
        "plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "state": "AVAILABLE"
      }
    ],
    "created_at": "string",
    "default_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
    "er_instances": [
      {
        "asn": 64512,
        "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "project_id": "32f7402e18154ce5861c9989df956394",
        "region_id": "region-abc",
        "site_code": "site-abc"
      }
    ],
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "planes": [
      {
        "associate_er_tables": [
          {
            "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
            "project_id": "32f7402e18154ce5861c9989df956394",
            "region_id": "region-abc"
          }
        ],
        "custom_er_connections": [
          {
            "connection": [
              {
                "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
                "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
                "project_id": null,
                "region_id": null
              }
            ],
            "index": 1
          }
        ],
        "exclude_er_connections": [
          [
            {
              "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
              "project_id": "32f7402e18154ce5861c9989df956394",
              "region_id": "region-abc"
            }
          ]
        ],
        "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "is_full_mesh": true,
        "name": "name"
      }
    ],
    "state": "AVAILABLE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "string"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
