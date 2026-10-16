# ListUserEvents

查询用户事件，一次最多查询30天，支持最近30天的数据查询。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/user-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    query    查询结束时间，格式为：UTC时间，例如"1970-01-01T00:00:00Z"。
  --start_time
    required    string    query    查询起始时间，格式为：UTC时间，例如"1970-01-01T00:00:00Z"。
  --domain
    optional    string    query    域名
  --event_type
    optional    string    query    事件类型，英文逗号隔开。
  --limit
    optional    integer    query    用于分页查询，返回用户事件数量限制，取值范围0-1000。如果不指定，默认为100。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --resource_id
    optional    string    query    操作资源ID。
  --resource_name
    optional    string    query    操作资源名称。
  --username
    optional    string    query    用户名（精确搜索）。
```

## 请求示例

1. 执行 `hcloud Workspace ListUserEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUserEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_name": "value",
    "start_time": "value",
    "username": "value"
  }
}
```

```bash
hcloud Workspace ListUserEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    事件总数。
  items.[N].project_id
    string    项目id。
  items.[N].username
    string    用户名。
  items.[N].workspace_id
    string    企业id。
  items.[N].event_trace_id
    string    事件之间的关联id。
  items.[N].event_type
    string    事件类型。
  items.[N].event_time
    string    事件时间，格式为：UTC时间，例如"1970-01-01T00:00:00Z"。
  items.[N].resource_type
    string    操作对象类型。
  items.[N].resource_id
    string    操作对象id。
  items.[N].resource_name
    string    操作对象名称。
  items.[N].client_type
    string    客户端类型。
  items.[N].client_ip
    string    客户端ip。
  items.[N].client_mac
    string    客户端mac地址。
  items.[N].client_version
    string    客户端版本。
  items.[N].source_ip
    string    操作用户源ip。
  items.[N].is_success
    boolean    是否成功。
  items.[N].error_code
    string    错误码。
  items.[N].error_msg
    string    错误描述。
  items.[N].action_type
    string    触发事件的类型，USER-用户触发，SYSTEM-系统触发。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "client_ip": "127.0.0.1",
      "client_mac": "xx.xx.xx.xx",
      "client_type": "WINDOWS",
      "error_code": "WKS.00000000",
      "error_msg": "OK",
      "event_time": "1970-01-01T00:00:00Z",
      "event_trace_id": "407481bd-65b4-4de4-a553-67d858cbe29b",
      "event_type": "loginByPassword",
      "is_success": true,
      "project_id": "xxx",
      "resource_id": "407481bd-65b4-4de4-a553-67d858cbe29b",
      "resource_name": "DESKTOP-01",
      "resource_type": "USER",
      "source_ip": "127.0.0.1",
      "username": "xxx",
      "workspace_id": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
