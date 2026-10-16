# ListGlobalEips

查询已经绑定的GEIP列表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/binding-global-eips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_gateway_id
    required    string    path    互联网关ID
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --global_eip_id.[N]
    optional    array<string>    query    全局弹性IP的ID
  --global_eip_segment_id.[N]
    optional    array<string>    query    全局弹性IP(有掩码)的ID
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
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

1. 执行 `hcloud DC ListGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListGlobalEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "global_eip_id.[N]": [
      "value1"
    ],
    "global_eip_segment_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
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
hcloud DC ListGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  global_eips
    array    全局弹性公网IP
  global_eips.address_family
    string    geip的地址簇
  global_eips.cidr
    string    geip的地址ip/mask
  global_eips.created_time
    string    geip绑定时间
  global_eips.error_message
    string    geip绑定失败的原因
  global_eips.gcb_id
    string    带宽包的id
  global_eips.global_eip_id
    string    geip的id
  global_eips.global_eip_segment_id
    string    网段geip的id
  global_eips.ie_vtep_ip
    string    CloudPond的集群vtepIp
  global_eips.status
    string    geip的绑定状态
  global_eips.type
    string    geip类型：IP_ADDRESS/IP_SEGMENT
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
  "global_eips": [
    {
      "address_family": "string",
      "cidr": "string",
      "created_time": "string",
      "error_message": "string",
      "gcb_id": "string",
      "global_eip_id": "string",
      "global_eip_segment_id": "string",
      "ie_vtep_ip": "string",
      "status": "ACTIVE",
      "type": "IP_ADDRESS"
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
