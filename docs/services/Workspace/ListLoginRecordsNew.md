# ListLoginRecordsNew

该接口用于查询登录信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connections/desktops`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computer_name
    optional    string    query    计算机名（操作系统信息中可见）。
  --domain
    optional    string    query    域名筛选条件，用于根据域名筛选用户连接记录。
  --end_time
    optional    string    query    查询的终止时间。指定该参数后，返回的结果为此时间之前的所有登录记录。时间格式如：“2016-08-20T21:11Z”。起始时间不为空时，终止时间为必填参数。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    用于分页查询，返回登录记录数量限制,取值范围0-1000。如果不指定，默认为20。
  --max_network_rtt
    optional    integer    query    查询端到端时延的最大值。
  --min_network_rtt
    optional    integer    query    查询端到端时延的最小值。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --public_ip
    optional    string    query    终端出口IP。
  --start_time
    optional    string    query    查询的起始时间。指定该参数后，返回的结果为此时间之后的所有登录记录。时间格式如：“2016-08-20T21:11Z”。终止时间不为空时，起始时间为必填参数。
  --terminal_type
    optional    string    query    登录桌面的终端系统类型，当前支持：WI（云桌面客户端）。
  --user_name
    optional    string    query    登录桌面的用户名。
```

## 请求示例

1. 执行 `hcloud Workspace ListLoginRecordsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListLoginRecordsNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "domain": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "max_network_rtt": 1,
    "min_network_rtt": 1,
    "offset": 1,
    "public_ip": "value",
    "start_time": "value",
    "terminal_type": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListLoginRecordsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    用户登录记录总数。
  records.[N].tenantId
    string    租户id，不对外展示。
  records.[N].sid
    string    桌面sid。
  records.[N].transaction_id
    string    事务id。
  records.[N].computer_name
    string    计算机名。
  records.[N].user_name
    string    用户名。
  records.[N].terminal_mac
    string    终端MAC地址。
  records.[N].terminal_name
    string    终端名称。
  records.[N].terminal_ip
    string    终端IP。
  records.[N].client_version
    string    AccessClient版本。
  records.[N].terminal_type
    string    终端系统类型。
  records.[N].agent_version
    string    AccessAgent版本。
  records.[N].desktop_ip
    string    桌面IP。
  records.[N].connection_start_time
    string    开始连接时间。
  records.[N].connection_setup_time
    string    建立连接时间。
  records.[N].connection_end_time
    string    结束连接时间。
  records.[N].is_reconnect
    boolean    是否重连。
  records.[N].connection_failure_reason
    string    连接失败原因。
  records.[N].network_rtt
    integer    网络时延ms。
  records.[N].e2e_rtt
    integer    端到端时延 ms。
  records.[N].source_ip
    string    客户端源ip
  records.[N].public_ip
    string    客户端出网IP
  records.[N].enterprise_project_id
    string    企业项目ID。
  records.[N].desktop_id
    string    桌面ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "agent_version": "1.8.00005.10546",
      "client_version": "1.8.00005",
      "computer_name": "JY011",
      "connection_end_time": "2020-04-24T03:36:43Z",
      "connection_setup_time": "2020-04-24T03:02:49Z",
      "connection_start_time": "2020-04-24T03:02:47Z",
      "desktop_ip": "172.16.148.250",
      "is_reconnect": false,
      "public_ip": "0.0.0.0",
      "terminal_ip": "8.5.60.58",
      "terminal_mac": "00-ac-9c-c7-9a-df",
      "terminal_name": "DESKTOP-EG0P3TR",
      "terminal_type": "Windows 10",
      "user_name": "jy01@local.com"
    },
    {
      "agent_version": "1.8.00005.10546",
      "client_version": "1.8.00005",
      "computer_name": "JY011",
      "connection_end_time": "2020-04-23T22:45:00Z",
      "connection_setup_time": "2020-04-23T08:58:05Z",
      "connection_start_time": "2020-04-23T08:58:02Z",
      "desktop_ip": "172.16.148.250",
      "is_reconnect": false,
      "public_ip": "0.0.0.0",
      "terminal_ip": "8.5.60.58",
      "terminal_mac": "00-ac-9c-c7-9a-df",
      "terminal_name": "DESKTOP-EG0P3TR",
      "terminal_type": "Windows 10",
      "user_name": "jy01@local.com"
    }
  ],
  "total_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
