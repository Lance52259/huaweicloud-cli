# ListGdgwRouteTables

查询全域接入网关路由表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/gdgw/{{gdgw_id}}/routetables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gdgw_id
    required    string    path    全域接入网关ID
  --address_family.[N]
    optional    array<string>    query    地址簇
  --destination.[N]
    optional    array<string>    query    目的地址
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --nexthop.[N]
    optional    array<string>    query    下一条ID
```

## 请求示例

1. 执行 `hcloud DC ListGdgwRouteTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListGdgwRouteTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "gdgw_id": "value",
    "project_id": "value"
  },
  "query": {
    "address_family.[N]": [
      "value1"
    ],
    "destination.[N]": [
      "value1"
    ],
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "nexthop.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListGdgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gdgw_routetables
    array    全域接入网关路由表
  gdgw_routetables.address_family
    string    -
  gdgw_routetables.description
    string    路由描述
  gdgw_routetables.destination
    string    路由子网
  gdgw_routetables.gateway_id
    string    网关id
  gdgw_routetables.id
    string    路由id
  gdgw_routetables.nexthop
    string    下一跳id
  gdgw_routetables.obtain_mode
    string    路由类型:
    - customized: 默认路由
    - specific: 自定义路由
    - bgp: 动态路由
  gdgw_routetables.status
    string    路由状态:
    - ACTIVE: 下发正常
    - ERROR: 下发失败
    - PENDING_CREATE: 待下发
  gdgw_routetables.tenant_id
    string    租户id
  gdgw_routetables.type
    string    下一跳类型:
    - vif_peer: 虚拟接口对等体
    - gdgw: 全域接入网关
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    请求id
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gdgw_routetables": [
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
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string",
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
