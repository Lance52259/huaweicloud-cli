# UpdateConnectGateway

更新互联网关

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_gateway_id
    required    string    path    互联网关ID
  --connect_gateway.address_family
    optional    string    body    地址族信息
  --connect_gateway.description
    optional    string    body    描述信息
  --connect_gateway.name
    optional    string    body    网关名字
```

## 请求示例

1. 执行 `hcloud DC UpdateConnectGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateConnectGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connect_gateway": {
      "address_family": "value",
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC UpdateConnectGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connect_gateway
    string    -
  connect_gateway.access_site
    string    网关站点值
  connect_gateway.address_family
    string    地址族信息
    - ipv4: 仅支持ipv4模式
    - dual: 支持ipv4 和 ipv6 模式
  connect_gateway.bgp_asn
    integer    BGP类型AS号
  connect_gateway.created_time
    string    创建时间
  connect_gateway.current_geip_count
    integer    当前绑定的global eip数量
  connect_gateway.description
    string    描述信息
  connect_gateway.gateway_site
    string    网关位置
  connect_gateway.gcb_id
    string    带宽包id
  connect_gateway.id
    string    唯一ID
  connect_gateway.name
    string    网关名字
  connect_gateway.status
    string    网关状态
    - DOWN 未使用或关联设备状态为DOWN
    - ACTIVE 正常
    - ERROR 异常
  connect_gateway.tenant_id
    string    租户项目ID
  connect_gateway.updated_time
    string    更新时间
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connect_gateway": {
    "access_site": "string",
    "address_family": "ipv4",
    "bgp_asn": 0,
    "created_time": "string",
    "current_geip_count": 0,
    "description": "string",
    "gateway_site": "string",
    "gcb_id": "string",
    "id": "string",
    "name": "string",
    "status": "string",
    "tenant_id": "string",
    "updated_time": "string"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
