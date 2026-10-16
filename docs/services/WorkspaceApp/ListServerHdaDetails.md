# ListServerHdaDetails

查询服务器的HDA相关信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-servers/access-agent/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --server_group_id
    optional    string    query    服务器组id。
  --server_name
    optional    string    query    服务器名称。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListServerHdaDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListServerHdaDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "server_group_id": "value",
    "server_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListServerHdaDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].server_id
    string    服务器id。
  items.[N].machine_name
    string    机器名称。
  items.[N].maintain_status
    boolean    服务器维护状态：
    - true : 维护态的实例。
    - false: 非维护态的实例。
  items.[N].server_name
    string    服务器名称。
  items.[N].server_group_id
    string    服务器组id。
  items.[N].server_group_name
    string    服务器组名称。
  items.[N].sid
    string    服务器的sid。
  items.[N].session_count
    integer    会话数量。
  items.[N].status
    string    实例的状态：
    * `UNREGISTER` - 未就绪
    * `REGISTERED` - 就绪状态
    * `MAINTAINING` - 维护中
    * `FREEZE` - 冻结
    * `STOPPED` - 停止
    * `NONE` - 异常状态
  items.[N].current_version
    string    当前的accessAgent版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "current_version": "22.10.0.1020",
      "machine_name": "APS-DDP9KKUYTR",
      "maintain_status": true,
      "server_group_id": "489533790436196976",
      "server_group_name": "测试使用服务器组",
      "server_id": "489533790436196976",
      "server_name": "APS-20221011032502-DL51DUK113",
      "session_count": 10,
      "sid": "489533790436196976",
      "status": "UNREGISTER"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
