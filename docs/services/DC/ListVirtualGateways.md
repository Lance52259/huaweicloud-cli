# ListVirtualGateways

查询虚拟网关列表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/virtual-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤资源实例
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
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
  --vpc_id.[N]
    optional    array<string>    query    通过VPC-ID过滤虚拟网关实例
```

## 请求示例

1. 执行 `hcloud DC ListVirtualGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListVirtualGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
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
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "vpc_id.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListVirtualGateways --cli-profile=profileName --cli-jsonInput=request.json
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
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    操作请求ID
  virtual_gateways
    array    虚拟网关对象列表
  virtual_gateways.admin_state_up
    boolean    管理状态：true或false
  virtual_gateways.bgp_asn
    integer    虚拟网关本地的BGP自冶域号(asn)
  virtual_gateways.description
    string    虚拟网关的描述
  virtual_gateways.device_id
    string    归属的设备ID
  virtual_gateways.enterprise_project_id
    string    实例所属企业项目ID
  virtual_gateways.enterprise_router_id
    string    虚拟网关接入的ER的ID
  virtual_gateways.id
    string    虚拟网关的ID
  virtual_gateways.local_ep_group
    array    虚拟网关到访问云上服务IPv4子网列表，通常是vpc的cidrs
  virtual_gateways.local_ep_group_ipv6
    array    预留字段用于虚拟网关到访问云上服务IPv6子网列表，通常是vpc的cidrs
  virtual_gateways.name
    string    虚拟网关的名字
  virtual_gateways.public_border_group
    string    归属的可用区对应的边界组(public border group)，标识是否homezone局点。
  virtual_gateways.redundant_device_id
    string    归属的冗余设备ID
  virtual_gateways.status
    string    操作状态，合法值是：ACTIVE，DOWN，BUILD，ERROR，PENDING_CREATE，PENDING_UPDATE，PENDING_DELETE
  virtual_gateways.tags
    array    标签信息
  virtual_gateways.tags.key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  virtual_gateways.tags.value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  virtual_gateways.tenant_id
    string    实例所属项目ID。
  virtual_gateways.type
    string    虚拟网关类型：default
  virtual_gateways.vpc_id
    string    虚拟网关接入的VPC的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string",
  "virtual_gateways": [
    {
      "admin_state_up": true,
      "bgp_asn": 64513,
      "description": "My virtualGateway for prod",
      "device_id": "string",
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
      "id": "string",
      "local_ep_group": [
        "192.168.1.0/24"
      ],
      "local_ep_group_ipv6": [
        "string"
      ],
      "name": "vgw-192",
      "public_border_group": "string",
      "redundant_device_id": "string",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "32f7402e18154ce5861c9989df956394",
      "type": "default",
      "vpc_id": "2987769e-5e71-4e23-b69f-6fa1af39dc00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
