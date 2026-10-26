# UpdateVgwRouteTable

支持的修改操作:新增、删除、修改
注意：新增、删除、修改操作互斥，一次请求只能执行其中一类操作
注意：存量存在关联企业路由器的虚拟网关不支持查询路由表
- 新增下一跳路由
- 删除下一跳路由
- 修改路由描述

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/vgw/{{vgw_id}}/routetables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vgw_id
    required    string    path    vgw_id
  --dry_run
    optional    boolean    body    是否dry run模式执行
  --vgw_routetable
    optional    object    body    -
  --vgw_routetable.add_routes.[N]
    optional    object    body    需要添加的路由
  --vgw_routetable.add_routes.[N].description
    optional    string    body    路由描述
  --vgw_routetable.add_routes.[N].destination
    optional    string    body    路由子网
  --vgw_routetable.add_routes.[N].nexthop
    optional    string    body    下一跳id
  --vgw_routetable.add_routes.[N].type
    optional    string    body    下一跳类型:
    - vif_peer: 虚拟接口对等体
    - vpc: 虚拟私有云
    - vgw: 虚拟网关
  --vgw_routetable.del_routes.[N]
    optional    object    body    需要删除的路由
  --vgw_routetable.del_routes.[N].destination
    optional    string    body    路由子网
  --vgw_routetable.del_routes.[N].nexthop
    optional    string    body    下一跳id
  --vgw_routetable.del_routes.[N].type
    optional    string    body    下一跳类型:
    - vif_peer: 虚拟接口对等体
    - vpc: 虚拟私有云
    - vgw: 虚拟网关
  --vgw_routetable.update_routes.[N]
    optional    object    body    需要更新的路
    **仅更新该条路由的附加信息，不执行交换机的路由更新操作。当前支持更新：路由描述-description信息**
  --vgw_routetable.update_routes.[N].description
    optional    string    body    路由描述
  --vgw_routetable.update_routes.[N].destination
    optional    string    body    路由子网
  --vgw_routetable.update_routes.[N].nexthop
    optional    string    body    下一跳id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC UpdateVgwRouteTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateVgwRouteTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": true,
    "vgw_routetable": {
      "add_routes": [
        {
          "description": "value",
          "destination": "value",
          "nexthop": "value",
          "type": "value"
        }
      ],
      "del_routes": [
        {
          "destination": "value",
          "nexthop": "value",
          "type": "value"
        }
      ],
      "update_routes": [
        {
          "description": "value",
          "destination": "value",
          "nexthop": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC UpdateVgwRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
