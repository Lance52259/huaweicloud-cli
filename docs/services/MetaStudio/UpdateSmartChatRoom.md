# UpdateSmartChatRoom

该接口用于智能交互对话信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/smart-chat-rooms/{{room_id}}`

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
    required    string    path    智能交互对话ID。获取方法请参考[创建智能交互对话](CreateSmartChatRoom.xml)。
  --room_name
    required    string    body    对话名称
  --background_config.background_asset_id
    optional    string    body    **参数解释**：
    背景资产ID。
    > 背景是背景图片时，填图片资产ID。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --background_config.background_color_config
    optional    string    body    **参数解释**：
    纯色背景的RGB颜色值。
    **约束限制**：
    background_type=COLOR时需要填写。
    **取值范围**：
    字符长度0-16位
  --background_config.background_config
    optional    string    body    **参数解释**：
    背景文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    * background_type=IMAGE时需要填写。
    
    **取值范围**：
    字符长度1-2048位
    **默认取值**：
    不涉及。
  --background_config.background_image_config.dx
    optional    integer    body    **参数解释**：
    背景图片左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即dx <= 0，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  --background_config.background_image_config.dy
    optional    integer    body    **参数解释**：
    背景图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
     需要保证背景图片要铺满画布。即dy <= 0，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  --background_config.background_image_config.height
    optional    integer    body    **参数解释**：
    背景图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。height> 1080，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  --background_config.background_image_config.width
    optional    integer    body    **参数解释**：
    背景图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即width > 1080，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  --background_config.background_type
    optional    string    body    **参数解释**：
    背景类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * IMAGE：图片背景，指定图片用作分身数字人背景。
    * COLOR：纯色背景，指定颜色RGB值作为分身数字人背景。
    
    **默认取值**：
    不涉及
  --billing_mode
    optional    string    body    计费模式，默认值CONCURRENCY
    * CONCURRENCY：并发计费
    * CLIENT：按接入端计费
    * CLIENT_TOKENS: 按接入端计费（TOKENS）
  --chat_resource_config.[N].count_resource
    optional    integer    body    资源数量
  --chat_resource_config.[N].resource_id
    optional    string    body    资源id
  --chat_subtitle_config.dx
    optional    integer    body    **参数解释**：
    字幕左上角像素点坐标。
    
    横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  --chat_subtitle_config.dy
    optional    integer    body    **参数解释**：
    字幕左上角像素点坐标。
    
    横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  --chat_subtitle_config.height
    optional    integer    body    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  --chat_subtitle_config.width
    optional    integer    body    **参数解释**：
    图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  --chat_video_type
    optional    string    body    智能交互对话端配置。
    * COMPUTER: 电脑端
    * MOBILE: 手机端
    * HUB: 大屏
  --client_nums
    optional    integer    body    **参数解释**：
    允许接入终端端数量。
  --concurrency
    optional    integer    body    **参数解释**：
    并发路数。
    **约束限制**：
    默认没有并发路数，如果不配置并发数量，则无法启动智能交互对话任务。
  --default_language
    optional    string    body    默认语言，智能交互接口使用。默认值CN。
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  --enable_semantic_action
    optional    boolean    body    是否优先级加载模型资产
  --exit_mute_threshold
    optional    integer    body    **参数解释**：
    静默退出时长。
  --layer_config.[N].asset_id
    optional    string    body    **参数解释**：
    图层所需资产的资产id，外部资产信息无需填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --layer_config.[N].group_id
    optional    string    body    **参数解释**：
    多场景素材编组。同一group_id的素材，在应用全局时共享位置信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --layer_config.[N].image_config.image_url
    optional    string    body    **参数解释**：
    图片文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及
  --layer_config.[N].layer_type
    optional    string    body    **参数解释**：
    图层类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * HUMAN:  人物图层
    * IMAGE： 素材图片图层
    * VIDEO： 素材视频图层
    * TEXT: 素材文字图层
    
    **默认取值**：
    不涉及
  --layer_config.[N].position.dx
    optional    integer    body    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --layer_config.[N].position.dy
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --layer_config.[N].position.layer_index
    optional    integer    body    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  --layer_config.[N].rotation.angle
    optional    integer    body    **参数解释**：
    旋转角度。
    **取值范围**：
    角度范围0-360度。
    **默认取值**：
    0度。
    **约束限制**：
    以素材中心点旋转。
    视频素材不支持旋转
  --layer_config.[N].sequence_no
    optional    integer    body    **参数解释**：
    播放到对应的段落，显示对应的图层。该字段向前兼容，可以不填，字段可选。
    只支持直播业务。
    **约束限制**：
    段落sequence_no。
    **默认取值**：
    不涉及。
  --layer_config.[N].size.height
    optional    integer    body    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  --layer_config.[N].size.width
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --layer_config.[N].text_config.font_color
    optional    string    body    **参数解释**：
    字体颜色。RGB颜色值。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-16位
  --layer_config.[N].text_config.font_name
    optional    string    body    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  --layer_config.[N].text_config.font_size
    optional    integer    body    **参数解释**：
    字体大小（像素）。接口的取值范围为0-120，实际业务使用的取值范围要求为4-120，请以业务实际使用要求为准。
    
    **约束限制**：
    不涉及。
  --layer_config.[N].text_config.text_context
    optional    string    body    **参数解释**：
    文字图层的文本，内容需做Base64编码。
    
    示例：若想添加文字水印“测试文字水印”，那么text_context的值为：5rWL6K+V5paH5a2X5rC05Y2w
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  --layer_config.[N].video_config.is_play_the_entire_video
    optional    boolean    body    **参数解释**：
    是否播放完整个视频，true表示播放完整个视频，false表示当场景文本/音频结束时，视频也同时不再播放。
    
    特殊取值：
    默认值为false
    
    **约束限制**：
    不涉及。
  --layer_config.[N].video_config.loop_count
    optional    integer    body    **参数解释**：
    循环播放视频次数。
    
    特殊取值：
    * 0：表示不播放
    * -1：表示持续循环播放
    
    **约束限制**：
    不涉及。
  --layer_config.[N].video_config.video_cover_url
    optional    string    body    **参数解释**：
    视频封面文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  --layer_config.[N].video_config.video_sound
    optional    integer    body    **参数解释**：
    按照百分比，调整视频素材的音量，取值为0-100。
    
    特殊取值为0，表示不开启声音（默认值）。
    
    **约束限制**：
    不涉及。
  --layer_config.[N].video_config.video_url
    optional    string    body    **参数解释**：
    视频文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  --model_asset_id
    optional    string    body    数字人模型资产ID。
  --reuse_resource
    optional    boolean    body    是否允许使用未分配的并发数（端模式下不能复用），默认不使用。
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --robot_id
    optional    string    body    机器人ID。获取方法请参考[创建应用](CreateRobot.xml)。
  --room_description
    optional    string    body    对话描述。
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
  --voice_config_list.[N].language
    optional    string    body    语言类型。默认值CN。
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  --voice_config_list.[N].pitch
    optional    integer    body    音高。默认值100，最小值50，最大值200。
  --voice_config_list.[N].provider
    optional    string    body    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：EI TTS
    * MOBVOI：出门问问TTS
  --voice_config_list.[N].speed
    optional    integer    body    语速。默认值100，最小值50，最大值200。
    > 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
  --voice_config_list.[N].voice_asset_id
    optional    string    body    语音合成特征字符串
  --voice_config_list.[N].volume
    optional    integer    body    音量。默认值140，最小值90，最大值240。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio UpdateSmartChatRoom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateSmartChatRoom --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "background_config": {
      "background_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7b",
      "background_color_config": "string",
      "background_config": "https://{endpoint}/0d697589d98091f12f92c0073501cd79/8cb2f48a2cb006154794741933421100/b2f8a9e9c39b6dc7ed4c0cfd67366c6a.jpg?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1671241324\u0026Signature=tD38peKsCkh%2FygE3IffeLbewuEw%3D",
      "background_image_config": {
        "dx": -256,
        "dy": -512,
        "height": 1620,
        "width": 2880
      },
      "background_type": "IMAGE"
    },
    "billing_mode": "CONCURRENCY",
    "chat_resource_config": [
      {
        "count_resource": 0,
        "resource_id": "string"
      }
    ],
    "chat_subtitle_config": {
      "dx": 256,
      "dy": 0,
      "height": 0,
      "width": 0
    },
    "chat_video_type": "COMPUTER",
    "client_nums": 0,
    "concurrency": 0,
    "default_language": "CN",
    "enable_semantic_action": true,
    "exit_mute_threshold": 0,
    "layer_config": [
      {
        "asset_id": "string",
        "group_id": "string",
        "image_config": {
          "image_url": "string"
        },
        "layer_type": "HUMAN",
        "position": {
          "dx": 256,
          "dy": 512,
          "layer_index": 1
        },
        "rotation": {
          "angle": 0
        },
        "sequence_no": 1,
        "size": {
          "height": 0,
          "width": 0
        },
        "text_config": {
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "text_context": "string"
        },
        "video_config": {
          "is_play_the_entire_video": true,
          "loop_count": 0,
          "video_cover_url": "string",
          "video_sound": 0,
          "video_url": "string"
        }
      }
    ],
    "model_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7a",
    "reuse_resource": true,
    "review_config": {
      "no_need_review": true
    },
    "robot_id": "e37a28485f684769aa537466e719629d",
    "room_description": "课件",
    "room_name": "云笙展厅",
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
    "voice_config": {
      "pitch": 0,
      "speed": 0,
      "voice_asset_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
      "volume": 0
    },
    "voice_config_list": [
      {
        "language": "CN",
        "pitch": 0,
        "provider": "string",
        "speed": 0,
        "voice_asset_id": "string",
        "volume": 0
      }
    ]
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
hcloud MetaStudio UpdateSmartChatRoom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  room_name
    string    对话名称
  room_description
    string    对话描述。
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
  model_asset_id
    string    数字人模型资产ID。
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
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  robot_id
    string    机器人ID。获取方法请参考[创建应用](CreateRobot.xml)。
  billing_mode
    string    计费模式，默认值CONCURRENCY
    * CONCURRENCY：并发计费
    * CLIENT：按接入端计费
    * CLIENT_TOKENS: 按接入端计费（TOKENS）
  reuse_resource
    boolean    是否允许使用未分配的并发数（端模式下不能复用），默认不使用。
  concurrency
    integer    **参数解释**：
    并发路数。
    **约束限制**：
    默认没有并发路数，如果不配置并发数量，则无法启动智能交互对话任务。
  client_nums
    integer    **参数解释**：
    允许接入终端端数量。
  default_language
    string    默认语言，智能交互接口使用。默认值CN。
    * CN：简体中文。
    * EN：英语。
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
  background_config.background_type
    string    **参数解释**：
    背景类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * IMAGE：图片背景，指定图片用作分身数字人背景。
    * COLOR：纯色背景，指定颜色RGB值作为分身数字人背景。
    
    **默认取值**：
    不涉及
  background_config.background_config
    string    **参数解释**：
    背景文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    * background_type=IMAGE时需要填写。
    
    **取值范围**：
    字符长度1-2048位
    **默认取值**：
    不涉及。
  background_config.background_color_config
    string    **参数解释**：
    纯色背景的RGB颜色值。
    **约束限制**：
    background_type=COLOR时需要填写。
    **取值范围**：
    字符长度0-16位
  background_config.background_asset_id
    string    **参数解释**：
    背景资产ID。
    > 背景是背景图片时，填图片资产ID。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  background_config.background_image_config.dx
    integer    **参数解释**：
    背景图片左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即dx <= 0，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  background_config.background_image_config.dy
    integer    **参数解释**：
    背景图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
     需要保证背景图片要铺满画布。即dy <= 0，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  background_config.background_image_config.width
    integer    **参数解释**：
    背景图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即width > 1080，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  background_config.background_image_config.height
    integer    **参数解释**：
    背景图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。height> 1080，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  layer_config.[N].layer_type
    string    **参数解释**：
    图层类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * HUMAN:  人物图层
    * IMAGE： 素材图片图层
    * VIDEO： 素材视频图层
    * TEXT: 素材文字图层
    
    **默认取值**：
    不涉及
  layer_config.[N].asset_id
    string    **参数解释**：
    图层所需资产的资产id，外部资产信息无需填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  layer_config.[N].group_id
    string    **参数解释**：
    多场景素材编组。同一group_id的素材，在应用全局时共享位置信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  layer_config.[N].sequence_no
    integer    **参数解释**：
    播放到对应的段落，显示对应的图层。该字段向前兼容，可以不填，字段可选。
    只支持直播业务。
    **约束限制**：
    段落sequence_no。
    **默认取值**：
    不涉及。
  layer_config.[N].position.dx
    integer    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  layer_config.[N].position.dy
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  layer_config.[N].position.layer_index
    integer    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  layer_config.[N].size.width
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  layer_config.[N].size.height
    integer    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  layer_config.[N].rotation.angle
    integer    **参数解释**：
    旋转角度。
    **取值范围**：
    角度范围0-360度。
    **默认取值**：
    0度。
    **约束限制**：
    以素材中心点旋转。
    视频素材不支持旋转
  layer_config.[N].image_config.image_url
    string    **参数解释**：
    图片文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及
  layer_config.[N].video_config.video_url
    string    **参数解释**：
    视频文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  layer_config.[N].video_config.video_cover_url
    string    **参数解释**：
    视频封面文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  layer_config.[N].video_config.loop_count
    integer    **参数解释**：
    循环播放视频次数。
    
    特殊取值：
    * 0：表示不播放
    * -1：表示持续循环播放
    
    **约束限制**：
    不涉及。
  layer_config.[N].video_config.video_sound
    integer    **参数解释**：
    按照百分比，调整视频素材的音量，取值为0-100。
    
    特殊取值为0，表示不开启声音（默认值）。
    
    **约束限制**：
    不涉及。
  layer_config.[N].video_config.is_play_the_entire_video
    boolean    **参数解释**：
    是否播放完整个视频，true表示播放完整个视频，false表示当场景文本/音频结束时，视频也同时不再播放。
    
    特殊取值：
    默认值为false
    
    **约束限制**：
    不涉及。
  layer_config.[N].text_config.text_context
    string    **参数解释**：
    文字图层的文本，内容需做Base64编码。
    
    示例：若想添加文字水印“测试文字水印”，那么text_context的值为：5rWL6K+V5paH5a2X5rC05Y2w
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  layer_config.[N].text_config.font_name
    string    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  layer_config.[N].text_config.font_size
    integer    **参数解释**：
    字体大小（像素）。接口的取值范围为0-120，实际业务使用的取值范围要求为4-120，请以业务实际使用要求为准。
    
    **约束限制**：
    不涉及。
  layer_config.[N].text_config.font_color
    string    **参数解释**：
    字体颜色。RGB颜色值。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-16位
  review_config.no_need_review
    boolean    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  chat_subtitle_config.dx
    integer    **参数解释**：
    字幕左上角像素点坐标。
    
    横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  chat_subtitle_config.dy
    integer    **参数解释**：
    字幕左上角像素点坐标。
    
    横屏（16:9）视频像素为1920x1080；竖屏（9:16）视频像素为1080x1920。
  chat_subtitle_config.width
    integer    **参数解释**：
    图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  chat_subtitle_config.height
    integer    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
  chat_video_type
    string    智能交互对话端配置。
    * COMPUTER: 电脑端
    * MOBILE: 手机端
    * HUB: 大屏
  exit_mute_threshold
    integer    **参数解释**：
    静默退出时长。
  enable_semantic_action
    boolean    是否优先级加载模型资产
  room_id
    string    对话ID。
  create_time
    string    智能交互对话创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  update_time
    string    智能交互对话更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  cover_url
    string    对话封面图URL
  is_pool_mode
    boolean    是否是资源池模式
  chat_resource_config.[N].resource_id
    string    资源id
  chat_resource_config.[N].count_resource
    integer    资源数量
  chat_resource_config.[N].resource_source
    string    资源来源。
    * PURCHASED: 购买
    * SP_ALLOCATED：SP分配
    * ADMIN_ALLOCATED：系统管理员分配
    > * 开通按需；购买按需套餐包、一次性资源、包周期等都属于PURCHASED。
  chat_resource_config.[N].charge_mode
    string    资源计费类型。
    * PERIODIC: 包周期
    * ONE_TIME：一次性计费
    * ON_DEMAND: 按需计费
    > * 一次性计费包括：租户订购的一次性资源，SP管理员分配给租户的一次性资源，SP管理员分配给租户的按需套餐包资源，系统管理员分配的资源（分钟数等）。
  chat_resource_config.[N].resource_nums
    integer    资源数量。智能交互并发路数。
  chat_resource_config.[N].resource_available_nums
    integer    可用资源数量。智能交互并发路数。
  chat_resource_config.[N].status
    string    资源状态。
    * ACTIVE: 正常
    * FREEZE：冻结
    * DELETED：退订或过期
  chat_resource_config.[N].expire_time
    string    资源过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "background_config": "string",
  "billing_mode": "CONCURRENCY",
  "chat_subtitle_config": "string",
  "chat_video_type": "COMPUTER",
  "client_nums": 0,
  "concurrency": 0,
  "default_language": "CN",
  "enable_semantic_action": true,
  "exit_mute_threshold": 0,
  "layer_config": [
    "string"
  ],
  "model_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7a",
  "reuse_resource": true,
  "review_config": {
    "no_need_review": true
  },
  "robot_id": "e37a28485f684769aa537466e719629d",
  "room_description": "课件",
  "room_name": "云笙展厅",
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
  "voice_config": "string",
  "voice_config_list": [
    "string"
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
