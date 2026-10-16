# ListSmartLiveScriptCommands

该接口用于查询租户未确认的剧本命令列表，仅限于需要做二次确认的特定用户使用。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-live-command/script-commands`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --job_id
    optional    string    query    根据任务ID 查询
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListSmartLiveScriptCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListSmartLiveScriptCommands --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio ListSmartLiveScriptCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数字人直播任务总数。
  scripts_commands.[N].room_id
    string    直播间ID
  scripts_commands.[N].job_id
    string    直播任务ID。
  scripts_commands.[N].command_id
    string    命令ID。
  scripts_commands.[N].command_time
    string    命令时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  scripts_commands.[N].scene_scripts.[N].script_name
    string    剧本名称
  scripts_commands.[N].scene_scripts.[N].model_asset_id
    string    数字人模型资产ID，可以从资产库中查询。
  scripts_commands.[N].scene_scripts.[N].shoot_scripts.[N].sequence_no
    integer    剧本序号。
  scripts_commands.[N].scene_scripts.[N].shoot_scripts.[N].title
    string    段落标题。
  scripts_commands.[N].scene_scripts.[N].shoot_scripts.[N].text
    string    段落话术内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "scripts_commands": [
    {
      "command_id": "xxxx-xxx-xxx-xx",
      "job_id": "26f06524-4f75-4b3a-a853",
      "room_id": "xxx-xxx-xx"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
