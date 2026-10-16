# ListGlobalDcGateways

查询专线全域接入网关列表，建议使用分页查询 分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/global-dc-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_connection_id.[N]
    optional    array<string>    query    云连接ID
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤资源实例
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --global_center_network_id.[N]
    optional    array<string>    query    全球中心网络ID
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
  --site_network_id.[N]
    optional    array<string>    query    站点网络ID
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
  --status.[N]
    optional    array<string>    query    根椐资源状态过滤实例
```

## 请求示例

1. 执行 `hcloud DC ListGlobalDcGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListGlobalDcGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_connection_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "global_center_network_id.[N]": [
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
    "site_network_id.[N]": [
      "value1"
    ],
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
hcloud DC ListGlobalDcGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  global_dc_gateways
    array    全域接入网关列表。
  global_dc_gateways.address_family
    string    网关的地址簇，IPv4或者ipv6和IPv4双栈
    - ipv4
    - dual
  global_dc_gateways.admin_state_up
    boolean    该GDGW的管理状态，true为激活状态、false为冻结状态
  global_dc_gateways.available_peer_link_count
    integer    该全域接入网关上GDGW允许创建关联连接（PeerLink）的数量
  global_dc_gateways.bgp_asn
    integer    DGW对应BGP的ASN编号
  global_dc_gateways.created_time
    string    创建时间。
  global_dc_gateways.current_peer_link_count
    integer    全域接入网关(GDGW)上关联连接的数量，表示DGW挂载ER的数量
  global_dc_gateways.description
    string    描述信息
  global_dc_gateways.enterprise_project_id
    string    global-dc-gateway所属的企业项目ID。
  global_dc_gateways.global_center_network_id
    string    DGW加载的全球中心网络实例的ID
  global_dc_gateways.id
    string    专线全域接入网关（global-dc-gateway）ID
  global_dc_gateways.locales
    string    -
  global_dc_gateways.locales.en_us
    string    区域英文名称。
  global_dc_gateways.locales.zh_cn
    string    区域中文名称。
  global_dc_gateways.location_name
    string    DGW创建网关设备归属的位置
  global_dc_gateways.name
    string    global-dc-gateway名字。
  global_dc_gateways.reason
    string    失败原因
  global_dc_gateways.region_id
    string    DGW所属Region
  global_dc_gateways.status
    string    -
  global_dc_gateways.tags
    array    global-dc-gateway关联TAG。
  global_dc_gateways.tags.key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  global_dc_gateways.tags.value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  global_dc_gateways.tenant_id
    string    项目ID。
  global_dc_gateways.updated_time
    string    更新时间。
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_dc_gateways": [
    {
      "address_family": "ipv4",
      "admin_state_up": true,
      "available_peer_link_count": 5,
      "bgp_asn": "65001",
      "created_time": "2022-04-27T01:54:50.632Z",
      "current_peer_link_count": 2,
      "description": "global-dc-gateway-to-bj-region",
      "enterprise_project_id": "3cc6930f-f1d1-4172-a572-336eac9d2689",
      "global_center_network_id": "9ee69ef0-f1d1-4172-a572-336eac9d2689",
      "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
      "locales": {
        "en_us": "hangzhou-Odin",
        "zh_cn": "杭州奥丁"
      },
      "location_name": "北京-中金",
      "name": "global-dc-gateway-name",
      "reason": "global-dc-gateway-to-bj-region",
      "region_id": "cn-north4",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "cef6293371db41929ffd7459d5fd6e01",
      "updated_time": "2022-04-28T01:54:50.632Z"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "4ad3ef5a-5598-49ba-ab91-7c488cfe5723"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
