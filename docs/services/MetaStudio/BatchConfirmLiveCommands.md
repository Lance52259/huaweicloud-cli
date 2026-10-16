# BatchConfirmLiveCommands

该接口用于批量确认命令列表

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/smart-live-rooms/{{room_id}}/smart-live-jobs/{{job_id}}/batch-commands-confirm`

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
    required    string    path    任务ID。
  --room_id
    required    string    path    直播间ID。
  --action
    optional    string    body    确认操作。
    * confirm: 确认。
    * reject: 拒绝。
  --command
    optional    string    body    命令名称。
    - REWRITE_PLAY_SCRIPT: 动态编辑未播放剧本。
    - REWRITE_INTERACTION_RULES: 动态修改互动规则。
  --command_ids.[N]
    optional    array<string>    body    命令ID列表。不填则为全部未播放的插入命令均清理。
```

## 请求示例

1. 执行 `hcloud MetaStudio BatchConfirmLiveCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio BatchConfirmLiveCommands --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "command": "value",
    "command_ids": [
      {}
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud MetaStudio BatchConfirmLiveCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
