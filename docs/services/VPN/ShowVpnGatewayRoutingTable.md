# ShowVpnGatewayRoutingTable

查询VPN网关路由表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/routing-table`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vgw_id
    required    string    path    VPN网关实例ID
  --is_include_nexthop_resource
    optional    boolean    query    是否包含下一跳资源信息
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
  --offset
    optional    integer    query    分页查询的偏移量
```

## 请求示例

1. 执行 `hcloud VPN ShowVpnGatewayRoutingTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN ShowVpnGatewayRoutingTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  },
  "query": {
    "is_include_nexthop_resource": true,
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud VPN ShowVpnGatewayRoutingTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  routing_table
    array    VPN网关的路由表
  routing_table.as_path
    string    BGP路由的AS路径
  routing_table.destination
    string    目的地址
  routing_table.med
    integer    BGP路由的MED值
  routing_table.nexthop
    string    下一跳地址
  routing_table.nexthop_resource
    string    -
  routing_table.nexthop_resource.id
    string    下一跳资源ID
  routing_table.nexthop_resource.type
    string    下一跳资源类型
  routing_table.origin
    string    BGP路由来源
  routing_table.outbound_interface_ip
    string    出接口地址
  total_count
    integer    该网关下的路由总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "routing_table": [
    {
      "as_path": "string",
      "destination": "string",
      "med": 0,
      "nexthop": "string",
      "nexthop_resource": {
        "id": "string",
        "type": "vpn_connection"
      },
      "origin": "string",
      "outbound_interface_ip": "string"
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
