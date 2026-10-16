# ShowSmartChatJob

该接口用于查询数字人智能交互任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-chat/smart-chat-rooms/{{room_id}}/smart-chat-jobs/{{job_id}}/state`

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
  --job_id
    required    string    path    任务ID。
  --room_id
    required    string    path    智能交互对话ID，获取方法请参考[创建智能交互对话直播间](CreateSmartChatRoom.xml)。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowSmartChatJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowSmartChatJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowSmartChatJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    数字人智能交互对话任务ID。
  state
    string    数字人智能交互对话任务的状态。
    * WAITING: 等待
    * PROCESSING: 处理中
    * SUCCEED: 成功
    * FAILED: 失败
    * DELETING: 删除中
  duration
    number    数字人智能交互对话时长，单位秒。
  start_time
    string    数字人智能交互对话任务开始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  end_time
    string    数字人智能交互对话任务结束时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
  create_time
    string    数字人智能交互对话任务创建时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  lastupdate_time
    string    数字人智能交互对话任务最后更新时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  chat_subtitle_config.dx
    integer    字幕左上角像素点坐标。
    
    > *横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  chat_subtitle_config.dy
    integer    字幕左上角像素点坐标。
    
    > *横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  chat_subtitle_config.width
    integer    图层图片宽度像素值（相对画布大小）。
    > 横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  chat_subtitle_config.height
    integer    图层图片高度像素值（相对画布大小）。
    > 横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  video_config.width
    integer    视频宽度。
    
    单位：像素。
    
    最小值320，最大值2560。
    > * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率。4K分辨率视频需要分身数字人模型支持4K的情况下才能使用。
    > * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像宽度为width。
    > * 分身数字人直播目前只支持1080x1920。
  video_config.height
    integer    视频高度。
    
    单位：像素。
    
    最小值320，最大值2560。
    > * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率分辨率。
    > * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像高度为height。
    > * 分身数字人直播目前只支持1080x1920。
  voice_config_list.[N].voice_asset_id
    string    语音合成特征字符串
  voice_config_list.[N].speed
    integer    语速。默认值100，最小值50，最大值200。
    > 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
  voice_config_list.[N].pitch
    integer    音高。默认值100，最小值50，最大值200。
  voice_config_list.[N].volume
    integer    音量。默认值140，最小值90，最大值240。
  voice_config_list.[N].provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：EI TTS
    * MOBVOI：出门问问TTS
  voice_config_list.[N].language
    string    语言类型。默认值CN。
    * CN：中文。
    * EN：英文。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  voice_config_list.[N].language_desc
    string    语言描述。
  chat_video_type
    string    智能交互对话端配置。
    * COMPUTER: 电脑端
    * MOBILE: 手机端
    * HUB: 大屏
  is_transparent
    boolean    是否透明背景
  default_language
    string    默认语言，智能交互接口使用。默认值CN。
    * CN：中文。
    * EN：英文。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  client_id
    string    clientId
  is_pool_mode
    boolean    是否是资源池模式
  job_finish_reason
    string    对话结束原因
    * NORMAL：正常结束
    * MUTE_TIMEOUT：静音超时
  rtc_room_info.app_id
    string    RTC应用ID。
  rtc_room_info.room_id
    string    RTC房间ID。
  rtc_room_info.users.[N].user_type
    string    用户类型。
    * CAPTURE: 直播助手，将摄像头获取视频流推送到RTC房间
    * ANIMATION: VDS服务，从RTC房间拉视频流生成动作数据
    * RENDER: 渲染服务，将动作数据渲染成数字人动画
    * PLAYER: 普通观看方，可选择原始视频流或者数字人动画视频流观看
    * INFERENCE_USER: 数字人推理端用户。从RTC房间接收音频流，并推送视频流到RTC房间
    * END_USER: 端侧用户。从推送音频流到RTC房间，并从RTC房间接收视频流
  rtc_room_info.users.[N].user_id
    string    RTC用户ID。
  rtc_room_info.users.[N].signature
    string    RTC鉴权token。
  rtc_room_info.users.[N].ctime
    integer    有效期。时间戳，单位：秒。
  chat_state
    integer    数字人智能交互对话的状态。
    0: 等待建链
    1: 等待关闭链路
    2: 建链成功
    3: 进入休眠
    4: 等待休眠
  language
    string    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  chat_access_address
    string    智能交互接入地址。
  chat_access_rest_address
    string    智能交互Rest接口接入地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "chat_access_address": "Domain:443",
  "chat_state": 0,
  "chat_subtitle_config": {
    "dx": 256,
    "dy": 256,
    "height": 256,
    "width": 256
  },
  "duration": 60,
  "end_time": "2023-01-18T16:30:36Z",
  "job_id": "38ch6xxxxxx5z233850af709crxxxxxx",
  "rtc_room_info": {
    "app_id": "8cb83827a73d4d4f8191eae56bfea550",
    "room_id": "41c86xxxxxx34253850af102cdxxxxxx",
    "users": [
      {
        "ctime": 1702866202,
        "signature": "83090ff53f3040xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxf4cb21585b781",
        "user_id": "eca4e308c4ed49f0b3822e5de33b34b6",
        "user_type": "PLAYER"
      }
    ]
  },
  "start_time": "2023-01-18T16:29:36Z",
  "state": "WAITING",
  "video_config": {
    "height": 1080,
    "width": 1920
  }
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
