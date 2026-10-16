# ListSmartChatRooms

该接口用于智能交互对话列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-chat-rooms`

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
  --end_time
    optional    string    query    结束时间。格式遵循：RFC 3339 如"2021-01-10T10:43:17Z"。
  --limit
    optional    integer    query    每页显示的条目数量。
  --model_name
    optional    string    query    按形象名称模糊查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --room_name
    optional    string    query    按智能交互对话名称模糊查询。
  --start_time
    optional    string    query    最近智能交互对话任务起始时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListSmartChatRooms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListSmartChatRooms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "model_name": "value",
    "offset": 1,
    "room_name": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud MetaStudio ListSmartChatRooms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    智能交互对话总数。
  count_concurrency
    integer    **参数解释**：
    智能交互对话总并发路数。
  count_client_nums
    integer    **参数解释**：
    智能交互对话按接入端计费总路数。
  count_client_nums_token
    integer    **参数解释**：
    智能交互对话按接入端计费（Token）总路数。
  smart_chat_rooms.[N].room_id
    string    智能交互对话ID
  smart_chat_rooms.[N].room_name
    string    智能交互对话名称
  smart_chat_rooms.[N].room_description
    string    智能交互对话描述。
  smart_chat_rooms.[N].robot_id
    string    机器人ID。
  smart_chat_rooms.[N].cover_url
    string    对话封面图URL
  smart_chat_rooms.[N].model_infos.model_asset_id
    string    模型资产ID，可以从资产库中查询。
  smart_chat_rooms.[N].model_infos.asset_name
    string    资产名称
  smart_chat_rooms.[N].model_infos.backup_model_asset_ids.[N]
    array<string>    主播轮换时备选主播数字人资产ID（仅形象资产，不包含音色），可以从资产库中查询。
  smart_chat_rooms.[N].voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  smart_chat_rooms.[N].voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  smart_chat_rooms.[N].voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  smart_chat_rooms.[N].voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  smart_chat_rooms.[N].billing_mode
    string    计费模式，默认值CONCURRENCY
    * CONCURRENCY：并发计费
    * CLIENT：按接入端计费
    * CLIENT_TOKENS: 按接入端计费（TOKENS）
  smart_chat_rooms.[N].reuse_resource
    boolean    是否允许使用未分配的并发数（端模式下不能复用），默认不使用。
  smart_chat_rooms.[N].concurrency
    integer    **参数解释**：
    并发路数。
  smart_chat_rooms.[N].client_nums
    integer    **参数解释**：
    允许接入终端端数量。
  smart_chat_rooms.[N].voice_config_list.[N].voice_asset_id
    string    语音合成特征字符串
  smart_chat_rooms.[N].voice_config_list.[N].speed
    integer    语速。默认值100，最小值50，最大值200。
    > 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
  smart_chat_rooms.[N].voice_config_list.[N].pitch
    integer    音高。默认值100，最小值50，最大值200。
  smart_chat_rooms.[N].voice_config_list.[N].volume
    integer    音量。默认值140，最小值90，最大值240。
  smart_chat_rooms.[N].voice_config_list.[N].provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：EI TTS
    * MOBVOI：出门问问TTS
  smart_chat_rooms.[N].voice_config_list.[N].language
    string    语言类型。默认值CN。
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  smart_chat_rooms.[N].voice_config_list.[N].language_desc
    string    语言描述
  smart_chat_rooms.[N].default_language
    string    默认语言，智能交互接口使用。默认值CN。
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  smart_chat_rooms.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_chat_rooms.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_chat_rooms.[N].exit_mute_threshold
    integer    **参数解释**：
    静默退出时长。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "smart_chat_rooms": [
    {
      "create_time": "2022-11-30T06:59:55Z",
      "room_description": "云笙",
      "room_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "room_name": "云笙展厅",
      "update_time": "2022-12-05T12:30:37Z"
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
