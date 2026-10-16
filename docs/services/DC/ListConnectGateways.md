# ListConnectGateways

查询互联网关列表信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/connect-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --id.[N]
    optional    array<string>    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --name.[N]
    optional    array<string>    query    根据名字过滤查询，可查询多个名字。
  --offset
    optional    integer    query    分页偏移量
  --page_reverse
    optional    boolean    query    分页参数
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
  --status.[N]
    optional    array<string>    query    根椐资源状态过滤实例
```

## 请求示例

1. 执行 `hcloud DC ListConnectGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListConnectGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListConnectGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connect_gateways
    array    -
  connect_gateways.access_site
    string    网关站点值
  connect_gateways.address_family
    string    地址族信息
    - ipv4: 仅支持ipv4模式
    - dual: 支持ipv4 和 ipv6 模式
  connect_gateways.bgp_asn
    integer    BGP类型AS号
  connect_gateways.created_time
    string    创建时间
  connect_gateways.current_geip_count
    integer    当前绑定的global eip数量
  connect_gateways.description
    string    描述信息
  connect_gateways.gateway_site
    string    网关位置
  connect_gateways.gcb_id
    string    带宽包id
  connect_gateways.id
    string    唯一ID
  connect_gateways.name
    string    网关名字
  connect_gateways.status
    string    网关状态
    - DOWN 未使用或关联设备状态为DOWN
    - ACTIVE 正常
    - ERROR 异常
  connect_gateways.tenant_id
    string    租户项目ID
  connect_gateways.updated_time
    string    更新时间
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    请求ID
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connect_gateways": [
    {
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
