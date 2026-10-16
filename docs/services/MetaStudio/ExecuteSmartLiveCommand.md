# ExecuteSmartLiveCommand

该接口用于控制数字人直播过程。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/smart-live-rooms/{{room_id}}/smart-live-jobs/{{job_id}}/command`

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
  --command
    required    string    body    **参数解释**：
    命令名称。
    **约束限制**：
    不限制
    **取值范围**：
    * INSERT_PLAY_SCRIPT：插入表演脚本。用于互动回复。数字人不变，背景不变。params结构定义：[PlayTextInfo](metastudio_02_0014.xml)。
    * INSERT_PLAY_AUDIO：插入驱动音频。用于音频直接驱动。数字人不变，背景不变。params结构定义：[PlayAudioInfo](metastudio_02_0014.xml)。
    * REWRITE_PLAY_SCRIPT：动态编辑未播放剧本。params结构定义：[scene_scripts](CreateSmartLiveRoom.xml)。
    * REWRITE_INTERACTION_RULES：动态修改互动规则。params结构定义：[interaction_rules](CreateSmartLiveRoom.xml)。
    * GET_CURRENT_PLAYING_SCRIPTS：查询本轮剧本列表。响应为：[LivePlayingScriptList](metastudio_02_0014.xml)结构。
    * SHOW_LAYER：显示导播素材，用于直播导播。params结构定义：LiveGuideRuleInfo。
    * REFRESH_OUTPUT_URL：更新当前任务的rtmp推流信息。params结构定义： RefreshOutputUrlConfig。
    * GET_LIVE_JOB_CONFIG_INFO：获取任务中的房间信息。params结构定义：与[直播间详情响应体](ShowSmartLiveRoom.xml)一致。
    * CLEAN_UP_INSERT_COMMAND：清理未播放的插入命令。params结构定义：[CleanUpInsertCommand](metastudio_02_0014.xml)
    * RESET_EXIT_CONFIG: 重置退出参数。params结构定义 LiveExitConfig。例：{"command":"RESET_EXIT_CONFIG","params":{"max_live_duration":168,"auto_stop_mode":"FORCE_EXIT","max_exception_waiting_duration":60}}
    **默认取值**：
    不涉及
  --params
    optional    object    body    **参数解释**：
    命令参数。
    **约束限制**：
    不限制
    **取值范围**：
    参考COMMNAD说明。
    **默认取值**：
    不涉及
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
```

## 请求示例

1. 执行 `hcloud MetaStudio ExecuteSmartLiveCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ExecuteSmartLiveCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "params": "value",
    "review_config": {
      "no_need_review": true
    }
  },
  "path": {
    "job_id": "value",
    "project_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud MetaStudio ExecuteSmartLiveCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  command_id
    string    控制命令ID
  command
    string    命令名称。
    - INSERT_PLAY_SCRIPT：插入表演脚本。用于互动回复。数字人不变，背景不变。params结构定义：ShootScript。
    - REWRITE_PLAY_SCRIPT：动态编辑未播放剧本。params结构定义：scene_scripts。
    - INSERT_PLAY_AUDIO：插入驱动音频。用于音频直接驱动。数字人不变，背景不变。params结构定义：PlayAudioInfo。
    - GET_CURRENT_PLAYING_SCRIPTS：查询本轮剧本列表。响应为LivePlayingScriptList结构。
    - REFRESH_OUTPUT_URL：更新当前任务的rtmp推流信息。params结构定义： RefreshOutputUrlConfig。
    - REWRITE_INTERACTION_RULES：动态修改互动规则。params结构定义：interaction_rules。
    - GET_LIVE_JOB_CONFIG_INFO：获取任务中的房间信息。params结构定义：SmartLiveRoomInfo。
    - CLEAN_UP_INSERT_COMMAND：清理未播放的插入命令。params结构定义：[CleanUpInsertCommand](metastudio_02_0014.xml)
    - RESET_EXIT_CONFIG: 重置退出参数。params结构定义：LiveExitConfig
  result
    string    命令执行结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "command": "GET_CURRENT_PLAYING_SCRIPTS",
  "result": ""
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
