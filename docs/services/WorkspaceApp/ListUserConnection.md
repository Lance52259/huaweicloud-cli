# ListUserConnection

查询用户登录记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/user-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --agent_version
    optional    string    body    aps hda版本。
  --client_name
    optional    string    body    客户端名称。
  --client_type
    optional    string    body    客户端操作系统类型：
    - Mac
    - Windows
  --client_version
    optional    string    body    客户端版本。
  --connect_flag
    optional    string    body    连接标志，目前值为0。
  --connect_type
    optional    string    body    用户连接类别,1代表共享桌面，2代表普通应用。
  --failed_code
    optional    string    body    连接失败状态码。
  --failed_reason
    optional    string    body    连接失败原因。
  --id
    optional    string    body    登录记录唯一标识ID。
  --login_end_time
    optional    string    body    登录应用结束时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中login_start_time与login_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --login_start_time
    optional    string    body    登录应用开始时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中login_start_time与login_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --machine_name
    optional    string    body    应用服务器名称。
  --machine_sid
    optional    string    body    应用服务器sid。
  --public_ip
    optional    string    body    客户端出口ip。
  --tenant_id
    optional    string    body    租户id。
  --update_time
    optional    string    body    登录应用开始时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z。
  --user_name
    optional    string    body    登录用户名称。
  --virtual_ip
    optional    string    body    会话虚拟ip。
  --vm_ip
    optional    string    body    应用服务器ip。
  --wi_ip
    optional    string    body    连接IP。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListUserConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListUserConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_version": "23.2.2.0423",
    "client_name": "Y002516E2p1",
    "client_type": "Windows 10",
    "client_version": "23.2.2.0",
    "connect_flag": "0",
    "connect_type": "2",
    "failed_code": "500",
    "failed_reason": "failedReason",
    "id": "8cdf5127036b11ee9f75fa163e289e5a",
    "login_end_time": "2022-03-07T10:40:43Z",
    "login_start_time": "2022-03-07T10:40:43Z",
    "machine_name": "APS-XS1QJ3TA7T",
    "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
    "public_ip": "0.0.0.0",
    "tenant_id": "a4da8115***464ead3a309130523f",
    "update_time": "2022-03-07T10:40:43Z",
    "user_name": "user001@wksapp***.huawei.com",
    "virtual_ip": "0.0.0.0",
    "vm_ip": "0.0.0.0",
    "wi_ip": "0.0.0.0"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListUserConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    主键。
  items.[N].connect_type
    string    连接类型。
  items.[N].user_name
    string    登录用户。
  items.[N].desktop_group_name
    string    桌面组名。
  items.[N].pre_conn_time
    string    预连接时间。
  items.[N].start_time
    string    开始时间。
  items.[N].end_time
    string    结束时间。
  items.[N].machine_sid
    string    应用服务器sid。
  items.[N].machine_name
    string    应用服务器名称。
  items.[N].failed_reason
    string    连接失败原因。
  items.[N].failed_code
    string    连接失败状态码。
  items.[N].client_mac
    string    客户端Mac。
  items.[N].client_name
    string    客户端名称。
  items.[N].client_ip
    string    客户端ip。
  items.[N].client_version
    string    客户端版本。
  items.[N].client_type
    string    客户端操作系统类型。
  items.[N].agent_version
    string    aps hda版本。
  items.[N].vm_ip
    string    应用服务器ip。
  items.[N].connect_flag
    string    连接标志。
  items.[N].wi_ip
    string    连接IP。
  items.[N].update_time
    string    更新时间。
  items.[N].tenant_id
    string    租户id。
  items.[N].virtual_ip
    string    会话虚拟ip。
  items.[N].public_ip
    string    客户端出口ip。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "agent_version": "23.2.2.0423",
      "client_ip": "10.*73.108.206",
      "client_mac": "c8-d9-d2-**-3a-57",
      "client_name": "Y002516E2p1",
      "client_type": "Windows 10",
      "client_version": "23.2.2.0",
      "connect_flag": "0",
      "connect_type": "2",
      "failed_code": "",
      "failed_reason": "",
      "id": "394",
      "machine_name": "APS-XS1QJ3TA7T",
      "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
      "pre_conn_time": "2023-06-05T03:34:43Z",
      "start_time": "2023-06-05T06:37:47Z",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "update_time": "2023-06-05T06:37:47Z",
      "user_name": "user001@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.248.130",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    },
    {
      "agent_version": "23.5.0.0519",
      "client_ip": "10.**.**.151",
      "client_mac": "68-05-ca-**-c7-98",
      "client_name": "kdjhfkjhdghschd",
      "client_type": "Windows 10",
      "client_version": "23.5.0.0",
      "connect_flag": "0",
      "connect_type": "2",
      "end_time": "2023-05-23T09:16:15Z",
      "failed_code": "",
      "failed_reason": "",
      "id": "112",
      "machine_name": "APS-Z5OV9E157G",
      "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1395",
      "pre_conn_time": "2023-05-23T09:10:03Z",
      "start_time": "2023-05-23T09:10:04Z",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "update_time": "2023-05-23T09:16:15Z",
      "user_name": "nas01@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.83.5",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
