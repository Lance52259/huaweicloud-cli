# NeutronListFloatingIps

查询提交请求的租户有权限操作的所有浮动IP地址。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v2.0/floatingips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --fixed_ip_address
    optional    string    query    关联端口的私有IP地址。
  --floating_ip_address
    optional    string    query    浮动IP地址。
  --floating_network_id
    optional    string    query    外部网络的id。只能使用固定的外网，外部网络的信息请通过GET /v2.0/networks?router:external=True或GET /v2.0/networks?name={floating_network}或neutron net-external-list方式查询
  --id
    optional    string    query    浮动IP的id。
  --limit
    optional    integer    query    每页显示的条目数量。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id，当marker参数为无效id时，response将响应错误码400
  --page_reverse
    optional    boolean    query    False/True，是否设置分页的顺序。
  --port_id
    optional    string    query    端口id。
  --router_id
    optional    string    query    所属路由器id。
  --tenant_id
    optional    string    query    项目ID。
```

## 请求示例

1. 执行 `hcloud EIP NeutronListFloatingIps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP NeutronListFloatingIps/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "fixed_ip_address": "value",
    "floating_ip_address": "value",
    "floating_network_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "port_id": "value",
    "router_id": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud EIP NeutronListFloatingIps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  floatingips.[N].fixed_ip_address
    string    关联端口的私有IP地址。
  floatingips.[N].floating_ip_address
    string    浮动IP地址。
  floatingips.[N].floating_network_id
    string    外部网络的id。只能使用固定的外网，外部网络的信息请通过GET /v2.0/networks?router:external=True或GET /v2.0/networks?name={floating_network}或neutron net-external-list方式查询。
  floatingips.[N].id
    string    浮动IP地址的id。
  floatingips.[N].port_id
    string    端口id。
  floatingips.[N].router_id
    string    所属路由器id。
  floatingips.[N].status
    string    网络状态，可以为ACTIVE， DOWN或ERROR。
     DOWN：未绑定
     ACTIVE：绑定
     ERROR：异常
  floatingips.[N].tenant_id
    string    项目id。
  floatingips.[N].project_id
    string    项目id。
  floatingips.[N].dns_name
    string    DNS名称(目前仅广州局点支持)
  floatingips.[N].dns_domain
    string    DNS域地址(目前仅广州局点支持)
  floatingips.[N].created_at
    string    资源创建时间
     采用UTC时间
     格式：YYYY-MM-DDTHH:MM:SS
  floatingips.[N].updated_at
    string    资源更新时间
     采用UTC时间
     格式：YYYY-MM-DDTHH:MM:SS
  floatingips_links.[N].href
    string    页码url
  floatingips_links.[N].rel
    string    next:下一页
     previous:前一页
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "floatingips": [
    {
      "created_at": "2017-10-19T12:21:28",
      "dns_domain": "compute.hwclouds-dns.com.",
      "dns_name": "ecs-88-99-103-61",
      "fixed_ip_address": null,
      "floating_ip_address": "99.99.99.84",
      "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
      "id": "1a3a2818-d9b4-4a9c-8a19-5252c499d1cd",
      "port_id": null,
      "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "router_id": null,
      "status": "DOWN",
      "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "updated_at": "2018-07-30T12:52:13"
    }
  ],
  "floatingips_links": [
    {
      "href": "https://network.region.cn-southwest-2.hwclouds.com/v2.0/floatingips.json?limit=2000\u0026marker=000a6144-5010-46f2-bf06-6a1c94477ea3\u0026page_reverse=true",
      "rel": "previous"
    },
    {
      "href": "https://network.region.cn-southwest-2.hwclouds.com/v2.0/floatingips.json?limit=2000\u0026marker=d445e537-bc81-4039-9c7b-f9c1f5c73c78",
      "rel": "next"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
