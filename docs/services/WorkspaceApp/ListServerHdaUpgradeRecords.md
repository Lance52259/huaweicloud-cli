# ListServerHdaUpgradeRecords

查询服务器的HDA升级跟踪记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-servers/access-agent/upgrade-record`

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
```

## 请求示例

```bash
hcloud WorkspaceApp ListServerHdaUpgradeRecords --cli-profile=profileName --project_id=value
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
  items.[N].server_name
    string    服务器名称。
  items.[N].server_group_name
    string    服务器组名称。
  items.[N].sid
    string    服务器的sid。
  items.[N].current_version
    string    当前的accessAgent版本。
  items.[N].target_version
    string    目标的accessAgent版本。
  items.[N].upgrade_status
    string    HDA升级状态：
    - fail：升级失败
    - upgrade success：升级成功
  items.[N].upgrade_time
    string    更新时间。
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
      "server_group_name": "测试使用服务器组",
      "server_id": "489533790436196976",
      "server_name": "APS-20221011032502-DL51DUK113",
      "sid": "489533790436196976",
      "target_version": "22.10.0.1022",
      "upgrade_status": "SUCCESS",
      "upgrade_time": "2022-10-25 10:25:10"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
