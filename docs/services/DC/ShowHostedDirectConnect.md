# ShowHostedDirectConnect

查询合法作伙伴的Hosted专线类型.

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/hosted-connects/{{hosted_connect_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hosted_connect_id
    required    string    path    托管专线连接ID。
  --fields
    optional    array    query    显示字段列表
  --hosting_id
    optional    array    query    根椐运营专线ID过滤托管专线列表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --sort_dir
    optional    array    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ShowHostedDirectConnect --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ShowHostedDirectConnect --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "hosted_connect_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "hosting_id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ShowHostedDirectConnect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    操作请求ID
  hosted_connect.id
    string    托管专线ID
  hosted_connect.tenant_id
    string    实例所属项目ID。
  hosted_connect.name
    string    托管专线名字
  hosted_connect.description
    string    托管专线的描述信息
  hosted_connect.bandwidth
    integer    托管专线接入带宽，单位Mbps。
  hosted_connect.location
    string    专线的接入位置信息
  hosted_connect.peer_location
    string    托管专线对端所在的物理位置，省/市/街道或IDC名字。
  hosted_connect.hosting_id
    string    hosted物理专线对应的hosting物理专线的ID
  hosted_connect.provider
    string    专线线路的提供商
  hosted_connect.admin_state_up
    boolean    管理状态：true或false
  hosted_connect.vlan
    integer    hosted物理专线预分配的vlan。
  hosted_connect.status
    string    操作状态，合法值是：
    BUILD：已开通
    ACTIVE：托管专线正常
    DOWN：专线对应的端口处于down的状态，可能存在线路故障等异常。
    ERROR：托管专线异常
    PENDING_DELETE：删除中
    PENDING_UPDATE：更新中
    PENDING_CREATE：创建中
  hosted_connect.apply_time
    string    托管专线申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  hosted_connect.create_time
    string    托管专线创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  hosted_connect.provider_status
    string    托管专线的运营商操作状态，合法值是：ACTIVE， DOWN
  hosted_connect.port_type
    string    托管专线接入接口的类型，支持1G 10G 40G 100G
  hosted_connect.type
    string    托管专线的类型，类型包括标准(standard)，运营专线(hosting)，托管专线（hosted）[，一站式标准（onestop_standard），一站式托管（onestop_hosted）](tag:hws)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hosted_connect": {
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
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
