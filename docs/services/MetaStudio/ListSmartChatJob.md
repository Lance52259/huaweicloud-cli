# ListSmartChatJob

该接口用于查询数字人智能交互任务列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-chat/smart-chat-rooms/{{room_id}}/smart-chat-jobs`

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
  --room_id
    required    string    path    智能交互对话ID，获取方法请参考[创建智能交互对话直播间](CreateSmartChatRoom.xml)。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --state
    optional    string    query    任务状态，默认所有状态。
    
    可多个状态查询，使用英文逗号分隔。
    
    如state=CREATING,PUBLISHED
```

## 请求示例

1. 执行 `hcloud MetaStudio ListSmartChatJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListSmartChatJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "room_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "state": "value"
  }
}
```

```bash
hcloud MetaStudio ListSmartChatJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数字人智能交互对话任务总数。
  smart_chat_jobs.[N].job_id
    string    数字人智能交互对话任务ID。
  smart_chat_jobs.[N].state
    string    数字人智能交互对话任务的状态。
    * WAITING: 等待
    * PROCESSING: 处理中
    * SUCCEED: 成功
    * FAILED: 失败
    * DELETING: 删除中
  smart_chat_jobs.[N].duration
    number    数字人智能交互对话时长，单位秒。
  smart_chat_jobs.[N].start_time
    string    数字人智能交互对话任务开始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  smart_chat_jobs.[N].end_time
    string    数字人智能交互对话任务结束时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  smart_chat_jobs.[N].error_info.error_code
    string    错误码。
  smart_chat_jobs.[N].error_info.error_msg
    string    错误描述。
  smart_chat_jobs.[N].create_time
    string    数字人智能交互对话任务创建时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  smart_chat_jobs.[N].lastupdate_time
    string    数字人智能交互对话任务最后更新时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  smart_chat_jobs.[N].chat_subtitle_config.dx
    integer    字幕左上角像素点坐标。
    
    > *横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  smart_chat_jobs.[N].chat_subtitle_config.dy
    integer    字幕左上角像素点坐标。
    
    > *横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  smart_chat_jobs.[N].chat_subtitle_config.width
    integer    图层图片宽度像素值（相对画布大小）。
    > 横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  smart_chat_jobs.[N].chat_subtitle_config.height
    integer    图层图片高度像素值（相对画布大小）。
    > 横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  smart_chat_jobs.[N].video_config.width
    integer    视频宽度。
    
    单位：像素。
    
    最小值320，最大值2560。
    > * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率。4K分辨率视频需要分身数字人模型支持4K的情况下才能使用。
    > * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像宽度为width。
    > * 分身数字人直播目前只支持1080x1920。
  smart_chat_jobs.[N].video_config.height
    integer    视频高度。
    
    单位：像素。
    
    最小值320，最大值2560。
    > * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率分辨率。
    > * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像高度为height。
    > * 分身数字人直播目前只支持1080x1920。
  smart_chat_jobs.[N].voice_config_list.[N].voice_asset_id
    string    语音合成特征字符串
  smart_chat_jobs.[N].voice_config_list.[N].speed
    integer    语速。默认值100，最小值50，最大值200。
    > 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
  smart_chat_jobs.[N].voice_config_list.[N].pitch
    integer    音高。默认值100，最小值50，最大值200。
  smart_chat_jobs.[N].voice_config_list.[N].volume
    integer    音量。默认值140，最小值90，最大值240。
  smart_chat_jobs.[N].voice_config_list.[N].provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：EI TTS
    * MOBVOI：出门问问TTS
  smart_chat_jobs.[N].voice_config_list.[N].language
    string    语言类型。默认值CN。
    * CN：中文。
    * EN：英文。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  smart_chat_jobs.[N].voice_config_list.[N].language_desc
    string    语言描述。
  smart_chat_jobs.[N].chat_video_type
    string    智能交互对话端配置。
    * COMPUTER: 电脑端
    * MOBILE: 手机端
    * HUB: 大屏
  smart_chat_jobs.[N].is_transparent
    boolean    是否透明背景
  smart_chat_jobs.[N].default_language
    string    默认语言，智能交互接口使用。默认值CN。
    * CN：中文。
    * EN：英文。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  smart_chat_jobs.[N].client_id
    string    clientId
  smart_chat_jobs.[N].is_pool_mode
    boolean    是否是资源池模式
  smart_chat_jobs.[N].job_finish_reason
    string    对话结束原因
    * NORMAL：正常结束
    * MUTE_TIMEOUT：静音超时
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "smart_chat_jobs": [
    {
      "duration": 60,
      "end_time": "2022-01-18T16:30:36Z",
      "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "start_time": "2022-01-18T16:29:36Z",
      "state": "WAITING"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
