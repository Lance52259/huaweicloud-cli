# ListHostedDirectConnects

查询合作伙伴创建的托管专线连接列表.

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/hosted-connects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --hosting_id.[N]
    optional    array<string>    query    根椐运营专线ID过滤托管专线列表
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
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. 执行 `hcloud DC ListHostedDirectConnects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListHostedDirectConnects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ],
    "hosting_id.[N]": [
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
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value"
  }
}
```

```bash
hcloud DC ListHostedDirectConnects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hosted_connects
    array    -
  hosted_connects.admin_state_up
    boolean    管理状态：true或false
  hosted_connects.apply_time
    string    托管专线申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  hosted_connects.bandwidth
    integer    托管专线接入带宽，单位Mbps。
  hosted_connects.create_time
    string    托管专线创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  hosted_connects.description
    string    托管专线的描述信息
  hosted_connects.hosting_id
    string    hosted物理专线对应的hosting物理专线的ID
  hosted_connects.id
    string    托管专线ID
  hosted_connects.location
    string    专线的接入位置信息
  hosted_connects.name
    string    托管专线名字
  hosted_connects.peer_location
    string    托管专线对端所在的物理位置，省/市/街道或IDC名字。
  hosted_connects.port_type
    string    托管专线接入接口的类型，支持1G 10G 40G 100G
  hosted_connects.provider
    string    专线线路的提供商
  hosted_connects.provider_status
    string    托管专线的运营商操作状态，合法值是：ACTIVE， DOWN
  hosted_connects.status
    string    操作状态，合法值是：
    BUILD：已开通
    ACTIVE：托管专线正常
    DOWN：专线对应的端口处于down的状态，可能存在线路故障等异常。
    ERROR：托管专线异常
    PENDING_DELETE：删除中
    PENDING_UPDATE：更新中
    PENDING_CREATE：创建中
  hosted_connects.tenant_id
    string    -
  hosted_connects.type
    string    托管专线的类型，类型包括标准(standard)，运营专线(hosting)，托管专线（hosted）[，一站式标准（onestop_standard），一站式托管（onestop_hosted）](tag:hws)。
  hosted_connects.vlan
    integer    hosted物理专线预分配的vlan。
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    本次操作的请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hosted_connects": [
    {
      "admin_state_up": true,
      "apply_time": "2022-04-22T06:36:06.000Z",
      "bandwidth": 0,
      "create_time": "2022-04-22T06:36:06.000Z",
      "description": "string",
      "hosting_id": "string",
      "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
      "location": "string",
      "name": "string",
      "peer_location": "string",
      "port_type": "10G",
      "provider": "string",
      "provider_status": "ACTIVE",
      "status": "BUILD",
      "tenant_id": "32f7402e18154ce5861c9989df956394",
      "type": "hosted",
      "vlan": 0
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
