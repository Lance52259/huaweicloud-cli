# StartSmartLive

该接口用于启动数字人智能直播任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/smart-live-rooms/{{room_id}}/smart-live-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --room_id
    required    string    path    直播间ID。
  --co_streamer_config.streamer_action
    optional    string    body    **参数解释**：
    助播出声时主播行为设置。
    **约束限制**：
    不涉及
    **取值范围**：
    * SILENCE：静默
    * VOLUME_DOWN：音量降低
    
    **默认取值**：
    不涉及。
  --co_streamer_config.voice_config.pitch
    optional    integer    body    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  --co_streamer_config.voice_config.speed
    optional    integer    body    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  --co_streamer_config.voice_config.voice_asset_id
    optional    string    body    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --co_streamer_config.voice_config.volume
    optional    integer    body    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  --interaction_callback_url
    optional    string    body    **参数解释**：
    互动回调URL，含鉴权信息。
    互动规则trigger.reply_mode配置为CALLBACK时填写
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-2048位
    **默认取值**：
    不涉及。
  --job_run_config.allow_resource_type
    optional    string    body    允许使用资源类型。
    * PERIOD：使用包周期资源
    * ONDEMAND：使用按需资源
    * UNLIMITED：不限制资源类型
    * ONE_TIME：一次性资源
  --job_run_config.single_job_in_room
    optional    boolean    body    一个直播间是否仅允许一个正在直播的任务。
    * true: 限制直播间仅允许一个任务运行。
    * false: 不限制直播间任务运行数量。
  --live_event_callback_config.auth_type
    optional    string    body    **参数解释**：
    认证类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NONE：URL中自带认证。
    * MSS_A：HMACSHA256签名模式，在URL中追加参数hwSecret、hwTime。
      取值方式：hwSecret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)&hwTime=hex(timestamp)
    * MSS_A_HEAD：HMACSHA256签名模式，参数hwSecret、hwTime放置在Head中。
      取值方式：x-hw-mss-secret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)
        x-hw-mss-time=hex(timestamp)
    * MEITUAN_DEFAULT：仅用于美团平台调用回调使用。
  --live_event_callback_config.callback_event_type.[N]
    optional    array<string>    body    回调的直播事件类型
    * SHOOT_SCRIPT_SWITCH，剧本段落切换事件
    * RTMP_STREAM_STATE_CHANGE，RTMP链接发生变化回调事件
    * REPLY_COMMAND_FINISH，回复播放完成通知
  --live_event_callback_config.key
    optional    string    body    **参数解释**：
    密钥Key。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  --live_event_callback_config.live_event_type_callback_url
    optional    string    body    **参数解释**：
    直播事件回调地址，为https地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  --output_urls.[N]
    optional    array<string>    body    **参数解释**：
    RTMP视频推流第三方直播平台地址。
    > 直播过程中刷新地址，需要调用COMMAND命令REFRESH_OUTPUT_URL。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前仅支持一条RTMP出流地址。
    **默认取值**：
    不涉及。
  --play_policy.auto_play_script
    optional    boolean    body    **参数解释**：
    是否自动播放剧本。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：服务完成任务初始化后，自动播放剧本。
    * false：服务完成任务初始化后，等待信号后再开始播放剧本。
  --play_policy.is_rewrite_delay
    optional    boolean    body    **参数解释**：
    动态编辑未播放剧本是否需要下一轮生效。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：下一轮生效。
    * false：马上生效。
    **默认取值**：
    false
  --play_policy.live_exit_config.auto_stop_mode
    optional    string    body    **参数解释**：
    自动停止直播模式。
    * FORCE_EXIT：立即强制停止，不做其他逻辑处理。
    * SEGMENT_END:等待段落结束停止。
    * SCENE_END：等待场景结束停止。
    * SCRIPT_END：等待剧本结束停止。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则表示FORCE_EXIT。
  --play_policy.live_exit_config.max_exception_waiting_duration
    optional    integer    body    **参数解释**：
    最大异常等待时长。单位分钟。 
    此数值配置为n，则标识检测到异常n分钟后触发立即停止直播逻辑。
    当前数值最大为60（1小时），特殊的，0表示不限时。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则为系统默认值，当前为3分钟，默认值可能会根据服务运行状态进行少许调整。
  --play_policy.live_exit_config.max_live_duration
    optional    integer    body    **参数解释**：
    最大直播时长。单位小时。
    此数值配置为n，则标识起播后n小时后触发停止直播逻辑。
    当前数值最大为168（一周），特殊的，0表示不限时。
    **约束限制**：
    停止直播逻辑配置为立即停止则直播停止误差在5分钟之内。其他逻辑则加上处理时长。
    **默认取值**：
    不设置则表示不限时。
  --play_policy.need_independent_capture_client
    optional    boolean    body    **参数解释**：
    是否需要独立采集端。用于客户端播放与命令分离场景。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：分配CAPTURE、PLAYER两个RTC用户。
    * false：仅分配PLAYER一个RTC用户。
  --play_policy.play_mode
    optional    string    body    **参数解释**：
    驱动方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    * TEXT：文本驱动，即通过TTS合成语音。
    * AUDIO：语音驱动。
    * NO_PRESET：无预置剧本，人工控制模式。
  --play_policy.random_play_mode
    optional    string    body    **参数解释**：
    随机播报模式。
    **约束限制**：
    从第二轮播报开始随机。
    **取值范围**：
    * NONE：不启动随机播报。
    * SCENE：按场景随机播报。场景内段落按顺序播报。
    * SCRIPT_ITEM：按段落随机播报。场景按顺序播报。
    * SCENE_AND_SCRIPT_ITEM：场景和段落都随机播报。
  --play_policy.repeat_count
    optional    integer    body    **参数解释**：
    剧本重复播放次数。
    * -1：表示持续重复，直至人工停止。
    * 0：表示不重复，仅执行一次。
    * 其他值n：实际运行次数为n+1次。
    
    **约束限制**：
    不涉及。
  --rtc_callback_config.rtc_callback_event_type.[N]
    optional    array<string>    body    回调的直播事件类型
    * LIVE_PROGRESS，直播剧本进度通知
    * REPLY_COMMAND_FINISH， 回复播放完成通知
  --stream_keys.[N]
    optional    array<string>    body    **参数解释**：
    RTMP视频推流第三方直播平台流密钥，与推流地址对应。
    > 直播过程中刷新地址，需要调用COMMAND命令REFRESH_OUTPUT_URL。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前仅支持一条RTMP出流地址。
    **默认取值**：
    不涉及。
  --video_config.bitrate
    optional    integer    body    **参数解释**：
    输出平均码率。单位：kbps。
    **约束限制**：
    * 分身数字人视频制作采用质量优先，可能会超过设置的码率。
    * 分身数字人直播码率范围[1000, 8000]。
    
    **默认取值**：
    不涉及
  --video_config.clip_mode
    optional    string    body    **参数解释**：
    输出视频的剪辑方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    * RESIZE：视频缩放。
    * CROP：视频裁剪。
  --video_config.codec
    optional    string    body    **参数解释**：
    视频编码格式及视频文件格式。
    **约束限制**：
    仅分身数字人视频制作支持VP8和QTRLE编码。QTRLE编码时文本驱动字符数限制小于1500字，音频驱动音频长度小于5分钟。
    QTRLE编码需要先申请开通白名单后才能使用
    
    **取值范围**：
    * H264：h264编码，输出mp4文件。
    * VP8：vp8编码，输出webm文件。
    * QTRLE：qtrle ，输出mov文件。
    
    **默认取值**：
    H264
  --video_config.dx
    optional    integer    body    **参数解释**：
    裁剪视频左上角像素点横坐标。
    > 以模特分辨率为画布大小，比如1920*1080分辨率的模特，dx最小值是0，最大值是1920。
    
    **约束限制**：
    clip_mode= CROP时生效。
    **默认取值**：
    不涉及
  --video_config.dy
    optional    integer    body    **参数解释**：
    裁剪视频左上角像素点纵坐标。
    > 以模特分辨率为画布大小，比如1920*1080分辨率的模特，dy最小值是0，最大值是1080
    
    **约束限制**：
    clip_mode= CROP时生效。
    **默认取值**：
    不涉及
  --video_config.frame_rate
    optional    string    body    **参数解释**：
    帧率。单位：FPS。
    **约束限制**：
    分身数字人视频固定25FPS。
  --video_config.height
    optional    integer    body    **参数解释**：
    视频高度。
    
    单位：像素。
    **约束限制**：
    * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率分辨率。
    * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像高度为height。
    * 分身数字人直播和智能交互目前只支持1080x1920、1920x1080。
    
    **默认取值**：
    不涉及
  --video_config.is_enable_super_resolution
    optional    boolean    body    **参数解释**：
    视频是否开启超分。
    **约束限制**：
    仅分身数字人视频制作支持。
    **取值范围**
    * true: 开启
    * false: 不开启
  --video_config.is_end_at_first_frame
    optional    boolean    body    **参数解释**：
    视频结束帧是否跟起始帧相同。需要多个数字人视频无缝拼接时设置成true。
    **约束限制**：
    仅分身数字人视频制作支持，当视频制作时插入动作标签后此设置将失效。
    **取值范围**
    * true: 开启
    * false: 不开启
  --video_config.is_subtitle_enable
    optional    boolean    body    **参数解释**：
    输出的视频是否带字幕。
    **约束限制**：
    分身数字人直播暂时不支持字幕。
    
    **取值范围**：
    * true: 打开字幕
    * false: 关闭字幕
  --video_config.is_vocabulary_config_enable
    optional    boolean    body    **参数解释**：
    是否应用当前租户的读法配置
    **约束限制**：
    仅分身数字人视频制作支持。
    **取值范围**
    * true: 开启
    * false: 不开启
  --video_config.output_external_url
    optional    string    body    视频文件上传的外部URL。
     > * 需要先申请开通白名单后，才允许将视频上传到外部URL。
  --video_config.subtitle_config.dx
    optional    integer    body    **参数解释**：
    字幕框左下角像素点坐标。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --video_config.subtitle_config.dy
    optional    integer    body    **参数解释**：
    字幕框左下角像素点坐标。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --video_config.subtitle_config.font_color
    optional    string    body    **参数解释**：
    字幕字体颜色的RGB颜色值。
    **约束限制**：
    无
    **取值范围**：
    字符长度0-7位，固定长度
  --video_config.subtitle_config.font_name
    optional    string    body    **参数解释**：
    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  --video_config.subtitle_config.font_size
    optional    integer    body    **参数解释**：
    字体大小。接口的取值范围为0-120，实际业务使用的取值范围要求为24-120，请以业务实际使用要求为准。
    **约束限制**：
    不涉及。
  --video_config.subtitle_config.h
    optional    integer    body    **参数解释**：
    字幕框高度。
    **约束限制**：
    参数h用于方便前端计算字幕框左上角坐标，后台不使用该参数。
  --video_config.subtitle_config.opacity
    optional    number    body    **参数解释**：
    字幕字体不透明度，0表示完全透明，1表示完全不透明。默认1。
    **约束限制**：
    无
    **取值范围**：
    0-1
  --video_config.subtitle_config.stroke_color
    optional    string    body    **参数解释**：
    字幕字体描边颜色的RGB颜色值。
    **约束限制**：
    无
    **取值范围**：
    字符长度0-7位，固定长度
  --video_config.subtitle_config.stroke_thickness
    optional    number    body    **参数解释**：
    字幕字体描边粗细像素值。
    **约束限制**：
    无
    **取值范围**：
    0-50
  --video_config.subtitle_config.w
    optional    integer    body    **参数解释**：
    字幕框宽度。
    **约束限制**：
    * 字幕框宽度固定为屏幕宽度的80%
    * 参数w用于方便前端计算字幕框左上角坐标，后台不使用该参数
  --video_config.width
    optional    integer    body    **参数解释**：
    视频宽度。单位：像素。
    **约束限制**：
    * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率。4K分辨率视频需要分身数字人模型支持4K的情况下才能使用。
    * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像宽度为width。
    * 分身数字人直播和智能交互目前只支持1080x1920、1920x1080。
    
    **默认取值**：
    不涉及
  --view_mode
    optional    string    body    **参数解释**：
    横竖屏类型。
    **约束限制**：
    用户无需填写，通过video_config中分辨率判断
    **取值范围**：
    * LANDSCAPE：横屏。
    * VERTICAL： 竖屏。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio StartSmartLive --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio StartSmartLive --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "co_streamer_config": {
      "streamer_action": "SILENCE",
      "voice_config": {
        "pitch": 0,
        "speed": 0,
        "voice_asset_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
        "volume": 0
      }
    },
    "interaction_callback_url": "string",
    "job_run_config": {
      "allow_resource_type": "PERIOD",
      "single_job_in_room": true
    },
    "live_event_callback_config": {
      "auth_type": "NONE",
      "callback_event_type": [
        {}
      ],
      "key": "string",
      "live_event_type_callback_url": "string"
    },
    "output_urls": [
      {}
    ],
    "play_policy": {
      "auto_play_script": true,
      "is_rewrite_delay": true,
      "live_exit_config": {
        "auto_stop_mode": "FORCE_EXIT",
        "max_exception_waiting_duration": 0,
        "max_live_duration": 0
      },
      "need_independent_capture_client": true,
      "play_mode": "TEXT",
      "random_play_mode": "NONE",
      "repeat_count": 0
    },
    "rtc_callback_config": {
      "rtc_callback_event_type": [
        {}
      ]
    },
    "stream_keys": [
      {}
    ],
    "video_config": {
      "bitrate": 0,
      "clip_mode": "RESIZE",
      "codec": "H264",
      "dx": 256,
      "dy": 0,
      "frame_rate": "24",
      "height": 0,
      "is_enable_super_resolution": true,
      "is_end_at_first_frame": true,
      "is_subtitle_enable": true,
      "is_vocabulary_config_enable": true,
      "output_external_url": "https://{endpoint}/a5d295cdb345c11bd9f36bc22ced3a7a/test.mp3?AccessKeyId=dnhlruEz0ZPD8Y8wnodo\u0026Signature=E94GDa%2Bt3L%2F9mTnNXpFfGGFEe7c%3D",
      "subtitle_config": {
        "dx": 256,
        "dy": 0,
        "font_color": "string",
        "font_name": "string",
        "font_size": 0,
        "h": 0,
        "opacity": 0.5,
        "stroke_color": "string",
        "stroke_thickness": 0,
        "w": 0
      },
      "width": 0
    },
    "view_mode": "LANDSCAPE"
  },
  "path": {
    "project_id": "value",
    "room_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio StartSmartLive --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    直播任务ID。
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
  live_event_report_url
    string    直播事件上报地址。用户将自行获取的直播间事件上报到此地址，用于触发智能互动，自动回复话术。
  live_event_callback_config.live_event_type_callback_url
    string    **参数解释**：
    直播事件回调地址，为https地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  live_event_callback_config.auth_type
    string    **参数解释**：
    认证类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NONE：URL中自带认证。
    * MSS_A：HMACSHA256签名模式，在URL中追加参数hwSecret、hwTime。
      取值方式：hwSecret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)&hwTime=hex(timestamp)
    * MSS_A_HEAD：HMACSHA256签名模式，参数hwSecret、hwTime放置在Head中。
      取值方式：x-hw-mss-secret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)
        x-hw-mss-time=hex(timestamp)
    * MEITUAN_DEFAULT：仅用于美团平台调用回调使用。
  live_event_callback_config.key
    string    **参数解释**：
    密钥Key。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  live_event_callback_config.callback_event_type.[N]
    array<string>    回调的直播事件类型
    * SHOOT_SCRIPT_SWITCH，剧本段落切换事件
    * RTMP_STREAM_STATE_CHANGE，RTMP链接发生变化回调事件
    * REPLY_COMMAND_FINISH，回复播放完成通知
  live_warning_info.[N].warning_type
    string    告警类型。
    - TOO_LESSS_SCRIPT_ITEMS：段落（话术）数量太少。
    - TOO_SHORT_SCRIPT_TIME：段落（话术）总时长太短。
    - TOO_LESS_DANMAKU_RULES： 弹幕互动规则太少。
    - RANDOM_PLAY_CLOSED: 随机播放开关关闭。
    - ROTATION_MODEL_CLOSED: 主播轮转未配置。
  limit_duration
    integer    **参数解释**：
    配置的最大直播时长。单位小时。
    0 为不限制。
    **约束限制**：
    停止直播逻辑配置为立即停止则直播停止误差在5分钟之内。其他逻辑则加上处理时长。
    **默认取值**：
    不设置则表示不限时。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66"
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
