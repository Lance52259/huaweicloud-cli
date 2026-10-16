# Show2DDigitalHumanVideo

该接口用于查询分身数字人视频制作任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/2d-digital-human-videos/{{job_id}}`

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
  --show_script
    optional    boolean    query    是否需要返回剧本参数配置。
```

## 请求示例

1. 执行 `hcloud MetaStudio Show2DDigitalHumanVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio Show2DDigitalHumanVideo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "show_script": true
  }
}
```

```bash
hcloud MetaStudio Show2DDigitalHumanVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  state
    string    任务的状态。
    * WAITING：等待
    * PROCESSING：处理中
    * SUCCEED：成功
    * FAILED：失败
    * CANCELED：取消
    * BLOCK: 冻结
  job_type
    string    任务类型。
    * 2D_DIGITAL_HUMAN_VIDEO: 分身数字人视频制作任务
    * DIGITAL_HUMAN_PHOTO_VIDEO: 照片数字人视频制作任务
  start_time
    string    数字人视频制作开始时间。
  end_time
    string    数字人视频制作结束时间。
  duration
    number    **参数解释**：
    数字人视频内容时长。
  output_asset_config.asset_id
    string    输出视频资产ID。
  output_asset_config.asset_name
    string    输出视频资产名称。
  output_asset_config.cover_url
    string    视频封面URL。
  output_asset_config.preview_video_url
    string    预览视频下载URL。URL有效期24小时。
    > * 分身数字人视频制作不支持预览。
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
  create_time
    string    任务创建时间。
  lastupdate_time
    string    任务更新时间。
  script_id
    string    剧本ID。
  video_making_type
    string    视频生成类型。该参数取值是MODEL时，model_asset_id必填；取值是PICTURE时，human_image必填。
    * MODEL：通过分身数字人模型生成视频
    * PICTURE： 通过单张照片生成视频
    > * 该参数已废弃，照片数字人视频制作使用“创建照片分身数字人视频制作任务”接口。
  human_image
    string    人物照片，需要Base64编码。
    > * 该参数已废弃，照片数字人视频制作使用“创建照片分身数字人视频制作任务”接口。
  model_asset_id
    string    分身数字人模型资产ID，可以从资产库中查询。
  voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  video_config.clip_mode
    string    **参数解释**：
    输出视频的剪辑方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    * RESIZE：视频缩放。
    * CROP：视频裁剪。
  video_config.codec
    string    **参数解释**：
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
  video_config.bitrate
    integer    **参数解释**：
    输出平均码率。单位：kbps。
    **约束限制**：
    * 分身数字人视频制作采用质量优先，可能会超过设置的码率。
    * 分身数字人直播码率范围[1000, 8000]。
    
    **默认取值**：
    不涉及
  video_config.width
    integer    **参数解释**：
    视频宽度。单位：像素。
    **约束限制**：
    * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率。4K分辨率视频需要分身数字人模型支持4K的情况下才能使用。
    * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像宽度为width。
    * 分身数字人直播和智能交互目前只支持1080x1920、1920x1080。
    
    **默认取值**：
    不涉及
  video_config.height
    integer    **参数解释**：
    视频高度。
    
    单位：像素。
    **约束限制**：
    * clip_mode=RESIZE时，当前支持1920x1080、1080x1920、1280x720、720x1280、3840x2160、2160x3840六种分辨率分辨率。
    * clip_mode=CROP，裁剪后视频，（dx,dy）为原点，保留视频像高度为height。
    * 分身数字人直播和智能交互目前只支持1080x1920、1920x1080。
    
    **默认取值**：
    不涉及
  video_config.frame_rate
    string    **参数解释**：
    帧率。单位：FPS。
    **约束限制**：
    分身数字人视频固定25FPS。
  video_config.is_subtitle_enable
    boolean    **参数解释**：
    输出的视频是否带字幕。
    **约束限制**：
    分身数字人直播暂时不支持字幕。
    
    **取值范围**：
    * true: 打开字幕
    * false: 关闭字幕
  video_config.subtitle_config.dx
    integer    **参数解释**：
    字幕框左下角像素点坐标。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  video_config.subtitle_config.dy
    integer    **参数解释**：
    字幕框左下角像素点坐标。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  video_config.subtitle_config.h
    integer    **参数解释**：
    字幕框高度。
    **约束限制**：
    参数h用于方便前端计算字幕框左上角坐标，后台不使用该参数。
  video_config.subtitle_config.w
    integer    **参数解释**：
    字幕框宽度。
    **约束限制**：
    * 字幕框宽度固定为屏幕宽度的80%
    * 参数w用于方便前端计算字幕框左上角坐标，后台不使用该参数
  video_config.subtitle_config.font_name
    string    **参数解释**：
    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  video_config.subtitle_config.font_size
    integer    **参数解释**：
    字体大小。接口的取值范围为0-120，实际业务使用的取值范围要求为24-120，请以业务实际使用要求为准。
    **约束限制**：
    不涉及。
  video_config.subtitle_config.font_color
    string    **参数解释**：
    字幕字体颜色的RGB颜色值。
    **约束限制**：
    无
    **取值范围**：
    字符长度0-7位，固定长度
  video_config.subtitle_config.stroke_color
    string    **参数解释**：
    字幕字体描边颜色的RGB颜色值。
    **约束限制**：
    无
    **取值范围**：
    字符长度0-7位，固定长度
  video_config.subtitle_config.stroke_thickness
    number    **参数解释**：
    字幕字体描边粗细像素值。
    **约束限制**：
    无
    **取值范围**：
    0-50
  video_config.subtitle_config.opacity
    number    **参数解释**：
    字幕字体不透明度，0表示完全透明，1表示完全不透明。默认1。
    **约束限制**：
    无
    **取值范围**：
    0-1
  video_config.dx
    integer    **参数解释**：
    裁剪视频左上角像素点横坐标。
    > 以模特分辨率为画布大小，比如1920*1080分辨率的模特，dx最小值是0，最大值是1920。
    
    **约束限制**：
    clip_mode= CROP时生效。
    **默认取值**：
    不涉及
  video_config.dy
    integer    **参数解释**：
    裁剪视频左上角像素点纵坐标。
    > 以模特分辨率为画布大小，比如1920*1080分辨率的模特，dy最小值是0，最大值是1080
    
    **约束限制**：
    clip_mode= CROP时生效。
    **默认取值**：
    不涉及
  video_config.is_enable_super_resolution
    boolean    **参数解释**：
    视频是否开启超分。
    **约束限制**：
    仅分身数字人视频制作支持。
    **取值范围**
    * true: 开启
    * false: 不开启
  video_config.is_end_at_first_frame
    boolean    **参数解释**：
    视频结束帧是否跟起始帧相同。需要多个数字人视频无缝拼接时设置成true。
    **约束限制**：
    仅分身数字人视频制作支持，当视频制作时插入动作标签后此设置将失效。
    **取值范围**
    * true: 开启
    * false: 不开启
  video_config.output_external_url
    string    视频文件上传的外部URL。
     > * 需要先申请开通白名单后，才允许将视频上传到外部URL。
  video_config.is_vocabulary_config_enable
    boolean    **参数解释**：
    是否应用当前租户的读法配置
    **约束限制**：
    仅分身数字人视频制作支持。
    **取值范围**
    * true: 开启
    * false: 不开启
  shoot_scripts.[N]
    array<string>    剧本参数配置。
  background_music_config.music_asset_id
    string    **参数解释**：
    音乐资产ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  background_music_config.volume
    integer    **参数解释**：
    音乐音量。如100，表示音量100%，50表示音量50%。
    **约束限制**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-11-30T06:59:56Z",
  "duration": 60,
  "end_time": "2022-01-18T16:30:36Z",
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
  "lastupdate_time": "2022-11-30T07:00:09Z",
  "model_asset_id": "cda7e9a469ee9cf3ffc1ad62794a12ff",
  "output_asset_config": {
    "asset_id": "942e65a5fd219a2e01fb08d881cfadb9",
    "asset_name": "One Day",
    "cover_url": "https://{endpoint}/0d697589d98091f12f92c0073501cd79/942e65a5fd219a2e01fb08d881cfadb9/20d367508e62d3d4ad608cedbe81bd35.png?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1671241457\u0026Signature=zVGMVbI5ji9rr8epD1Cir5OGIRk%3D"
  },
  "script_id": "4b5b6effcf3b4c72a0baccb265111765",
  "shoot_scripts": [
    {
      "sequence_no": 0,
      "shoot_script": {
        "background_config": [
          {
            "background_config": "https://{endpoint}/0d697589d98091f12f92c0073501cd79/c7885ffdfb347337a890208ca7fd07e3/34534f0262813a6838bdcfb8bc949af6.jpg?AccessKeyId=WTEZCVDFUF3XHXCTPIJ8\u0026Expires=1686901332\u0026Signature=2E7Y7joo2NopBsU8u3iDnf2P9p8%3D",
            "background_type": "IMAGE"
          }
        ],
        "layer_config": [
          {
            "layer_type": "HUMAN",
            "position": {
              "dx": 656,
              "dy": 0,
              "layer_index": 1
            },
            "size": {
              "height": 1080,
              "width": 607
            }
          }
        ],
        "script_type": "TEXT",
        "text_config": {
          "text": "大家好，我是云玲。"
        }
      }
    }
  ],
  "start_time": "2022-01-18T16:29:36Z",
  "state": "SUCCESS",
  "video_config": {
    "bitrate": 5000,
    "codec": "H264",
    "frame_rate": 30,
    "height": 1280,
    "width": 720
  },
  "voice_config": {
    "pitch": 100,
    "speed": 100,
    "voice_asset_id": "f5e6a13eab4443fa85421191ad061780",
    "volume": 140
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
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "MSS.00000002",
  "error_msg": "Not Found"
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
