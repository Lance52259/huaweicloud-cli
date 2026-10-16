# ListVgwRouteTables

注意：存量存在关联企业路由器的虚拟网关不支持查询路由表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/vgw/{{vgw_id}}/routetables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vgw_id
    required    string    path    vgw_id
  --address_family.[N]
    optional    array<string>    query    query by address_family
  --destination.[N]
    optional    array<string>    query    query by destination
  --nexthop.[N]
    optional    array<string>    query    query by nexthop
```

## 请求示例

1. 执行 `hcloud DC ListVgwRouteTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListVgwRouteTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  },
  "query": {
    "address_family.[N]": [
      "value1"
    ],
    "destination.[N]": [
      "value1"
    ],
    "nexthop.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListVgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
  vgw_routetable
    array    虚拟网关路由表
  vgw_routetable.type
    string    -
  vgw_routetable.address_family
    string    -
  vgw_routetable.description
    string    路由描述
  vgw_routetable.destination
    string    路由子网
  vgw_routetable.gateway_id
    string    网关id
  vgw_routetable.id
    string    路由id
  vgw_routetable.nexthop
    string    下一跳id
  vgw_routetable.obtain_mode
    string    路由类型:
    - customized: 默认路由
    - specific: 自定义路由
    - bgp: 动态路由
  vgw_routetable.status
    string    路由状态:
    - ACTIVE: 下发正常
    - ERROR: 下发失败
    - PENDING_CREATE: 待下发
  vgw_routetable.tenant_id
    string    租户id
  vgw_routetable.type
    string    下一跳类型:
    - vif_peer: 虚拟接口对等体
    - gdgw: 全域接入网关
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "vgw_routetable": [
    {
      "address_family": "ipv4",
      "description": "string",
      "destination": "string",
      "gateway_id": "string",
      "id": "string",
      "nexthop": "string",
      "obtain_mode": "customized",
      "status": "ACTIVE",
      "tenant_id": "string",
      "type": "vif_peer"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
