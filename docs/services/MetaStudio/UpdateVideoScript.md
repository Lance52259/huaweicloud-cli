# UpdateVideoScript

该接口用于更新视频制作剧本。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-human-video-scripts/{{script_id}}`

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
  --script_id
    required    string    path    剧本ID。
  --action_config.action_interval
    optional    number    body    算法自动插入无语义动作的时间间隔。这个参数填0或者不填默认是间隔4秒，设置成255时不自动插入无语义动作。
  --audio_files.audio_file_url.[N].audio_file_download_url
    optional    string    body    语音驱动音频文件下载URL。查询脚本详情时返回。
  --audio_files.audio_file_url.[N].audio_file_upload_url
    optional    string    body    语音驱动音频文件上传URL。创建和更新脚本时返回。单个文件最大100M。支持上传MP3/WAV/M4A文件。
  --audio_files.audio_file_url.[N].audio_id
    optional    integer    body    audio id
  --audio_files.audio_file_url.[N].sequence_no
    optional    integer    body    剧本序号。
  --background_music_config.music_asset_id
    optional    string    body    **参数解释**：
    音乐资产ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  --background_music_config.volume
    optional    integer    body    **参数解释**：
    音乐音量。如100，表示音量100%，50表示音量50%。
    **约束限制**：
    不涉及。
  --model_asset_id
    optional    string    body    **参数解释**：
    数字人模型资产ID。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及
  --model_asset_type
    optional    string    body    **参数解释**：
    数字人模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * HUMAN_MODEL_2D：分身数字人
    
    **默认取值**：
    不涉及
  --priv_data
    optional    string    body    **参数解释**：
    私有数据，用户填写，原样带回。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-8192位
    **默认取值**：
    不涉及
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --script_description
    optional    string    body    **参数解释**：
    剧本描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  --script_name
    optional    string    body    **参数解释**：
    剧本名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用中英文字符，字符长度1-256位。
    **默认取值**：
    不涉及。
  --shoot_scripts.[N]
    optional    array<string>    body    剧本参数配置。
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
    不涉及。
    **取值范围**：
    * LANDSCAPE：横屏。
    * VERTICAL：竖屏。
  --voice_config.pitch
    optional    integer    body    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  --voice_config.speed
    optional    integer    body    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  --voice_config.voice_asset_id
    optional    string    body    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --voice_config.volume
    optional    integer    body    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud MetaStudio UpdateVideoScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateVideoScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_config": {
      "action_interval": 1
    },
    "audio_files": {
      "audio_file_url": [
        {
          "audio_file_download_url": "value",
          "audio_file_upload_url": "value",
          "audio_id": 1,
          "sequence_no": 1
        }
      ]
    },
    "background_music_config": {
      "music_asset_id": "value",
      "volume": 1
    },
    "model_asset_id": "value",
    "model_asset_type": "value",
    "priv_data": "value",
    "review_config": {
      "no_need_review": true
    },
    "script_description": "value",
    "script_name": "value",
    "shoot_scripts": [
      {}
    ],
    "video_config": {
      "bitrate": 1,
      "clip_mode": "value",
      "codec": "value",
      "dx": 1,
      "dy": 1,
      "frame_rate": "value",
      "height": 1,
      "is_enable_super_resolution": true,
      "is_end_at_first_frame": true,
      "is_subtitle_enable": true,
      "is_vocabulary_config_enable": true,
      "output_external_url": "value",
      "subtitle_config": {
        "dx": 1,
        "dy": 1,
        "font_color": "value",
        "font_name": "value",
        "font_size": 1,
        "h": 1,
        "opacity": 1,
        "stroke_color": "value",
        "stroke_thickness": 1,
        "w": 1
      },
      "width": 1
    },
    "view_mode": "value",
    "voice_config": {
      "pitch": 1,
      "speed": 1,
      "voice_asset_id": "value",
      "volume": 1
    }
  },
  "path": {
    "project_id": "value",
    "script_id": "value"
  }
}
```

```bash
hcloud MetaStudio UpdateVideoScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_id
    string    剧本ID
  audio_files.audio_file_url.[N].sequence_no
    integer    剧本序号。
  audio_files.audio_file_url.[N].audio_file_upload_url
    string    语音驱动音频文件上传URL。创建和更新脚本时返回。单个文件最大100M。支持上传MP3/WAV/M4A文件。
  audio_files.audio_file_url.[N].audio_file_download_url
    string    语音驱动音频文件下载URL。查询脚本详情时返回。
  audio_files.audio_file_url.[N].audio_id
    integer    audio id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
