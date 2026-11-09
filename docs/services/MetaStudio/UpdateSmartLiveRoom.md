# UpdateSmartLiveRoom

该接口用于智能直播间信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/smart-live-rooms/{{room_id}}`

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
  --room_name
    required    string    body    **参数解释**：
    直播间名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --backup_model_asset_ids.[N]
    optional    array<string>    body    **参数解释**：
    主播轮换时备选主播数字人资产ID（仅形象资产，不包含声音）。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前最大支持5个备选主播。
    数字人资产ID，字符长度0-64位。
    **默认取值**：
    不涉及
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
  --interaction_config.ignore_current_sentence
    optional    boolean    body    忽略互动回复中断句子后半句不再播放。用于立即中断场景。默认不忽略。
  --interaction_config.play_type
    optional    string    body    播放类型。
    - APPEND：追加，放置在场景播放队列尾部
    - INSERT： 插入，在两个音频文件，或者文本句末添加。
    - PLAY_NOW : 立即插入，收到指令后，立即播放，无需等待句末。
  --interaction_rules.[N]
    optional    array<string>    body    直播使用互动规则配置信息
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
  --live_event_callback_config.is_inheritance_platform_callback
    optional    boolean    body    **参数解释**：
    是否继承直播平台回调配置，默认true
    **约束限制**：
    不涉及。
    **取值范围**：
    true：继承直播平台callback配置
    false：不继承直播平台callback配置
    **默认取值**：
    false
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
  --priv_data
    optional    string    body    **参数解释**：
    匹配值私有数据，用户填写，原样带回。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-8192
    **默认取值**：
    不涉及。
  --relation_live_platform_info.live_id
    optional    string    body    直播ID。如果配置，则段落切换回调中会携带该信息。只能包含英文、数字、-、_。
    美团对应liveId
  --relation_live_platform_info.platform_id
    optional    string    body    直播平台ID。
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --room_description
    optional    string    body    **参数解释**：
    直播间描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  --room_type
    optional    string    body    **参数解释**：
    直播间类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NORMAL：普通直播间，直播间一直存在，可以反复开播
    * TEMP：临时直播间，直播任务结束后自动清理直播间。
    * TEMPLATE：直播间模板。
  --rtc_callback_config.rtc_callback_event_type.[N]
    optional    array<string>    body    回调的直播事件类型
    * LIVE_PROGRESS，直播剧本进度通知
    * REPLY_COMMAND_FINISH， 回复播放完成通知
  --scene_scripts.[N].background_config.[N].background_asset_id
    optional    string    body    **参数解释**：
    背景资产ID。
    > 背景是背景图片时，填图片资产ID。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --scene_scripts.[N].background_config.[N].background_color_config
    optional    string    body    **参数解释**：
    纯色背景的RGB颜色值。
    **约束限制**：
    background_type=COLOR时需要填写。
    **取值范围**：
    字符长度0-16位
  --scene_scripts.[N].background_config.[N].background_config
    optional    string    body    **参数解释**：
    背景文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    * background_type=IMAGE时需要填写。
    
    **取值范围**：
    字符长度1-2048位
    **默认取值**：
    不涉及。
  --scene_scripts.[N].background_config.[N].background_image_config.dx
    optional    integer    body    **参数解释**：
    背景图片左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即dx <= 0，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  --scene_scripts.[N].background_config.[N].background_image_config.dy
    optional    integer    body    **参数解释**：
    背景图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
     需要保证背景图片要铺满画布。即dy <= 0，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  --scene_scripts.[N].background_config.[N].background_image_config.height
    optional    integer    body    **参数解释**：
    背景图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。height> 1080，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  --scene_scripts.[N].background_config.[N].background_image_config.width
    optional    integer    body    **参数解释**：
    背景图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即width > 1080，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  --scene_scripts.[N].background_config.[N].background_type
    optional    string    body    **参数解释**：
    背景类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * IMAGE：图片背景，指定图片用作分身数字人背景。
    * COLOR：纯色背景，指定颜色RGB值作为分身数字人背景。
    
    **默认取值**：
    不涉及
  --scene_scripts.[N].dh_id
    optional    string    body    **参数解释**：
    数字人ID。对应形象和音色组合。
    **约束限制**：
    该字段暂未启用，无需填写。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].asset_id
    optional    string    body    **参数解释**：
    图层所需资产的资产id，外部资产信息无需填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --scene_scripts.[N].layer_config.[N].group_id
    optional    string    body    **参数解释**：
    多场景素材编组。同一group_id的素材，在应用全局时共享位置信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --scene_scripts.[N].layer_config.[N].image_config.image_url
    optional    string    body    **参数解释**：
    图片文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及
  --scene_scripts.[N].layer_config.[N].layer_type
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
  --scene_scripts.[N].layer_config.[N].position.dx
    optional    integer    body    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --scene_scripts.[N].layer_config.[N].position.dy
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --scene_scripts.[N].layer_config.[N].position.layer_index
    optional    integer    body    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  --scene_scripts.[N].layer_config.[N].rotation.angle
    optional    integer    body    **参数解释**：
    旋转角度。
    **取值范围**：
    角度范围0-360度。
    **默认取值**：
    0度。
    **约束限制**：
    以素材中心点旋转。
    视频素材不支持旋转
  --scene_scripts.[N].layer_config.[N].sequence_no
    optional    integer    body    **参数解释**：
    播放到对应的段落，显示对应的图层。该字段向前兼容，可以不填，字段可选。
    只支持直播业务。
    **约束限制**：
    段落sequence_no。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].size.height
    optional    integer    body    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  --scene_scripts.[N].layer_config.[N].size.width
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --scene_scripts.[N].layer_config.[N].text_config.font_color
    optional    string    body    **参数解释**：
    字体颜色。RGB颜色值。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-16位
  --scene_scripts.[N].layer_config.[N].text_config.font_name
    optional    string    body    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  --scene_scripts.[N].layer_config.[N].text_config.font_size
    optional    integer    body    **参数解释**：
    字体大小（像素）。接口的取值范围为0-120，实际业务使用的取值范围要求为4-120，请以业务实际使用要求为准。
    
    **约束限制**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].text_config.text_context
    optional    string    body    **参数解释**：
    文字图层的文本，内容需做Base64编码。
    
    示例：若想添加文字水印“测试文字水印”，那么text_context的值为：5rWL6K+V5paH5a2X5rC05Y2w
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].video_config.is_play_the_entire_video
    optional    boolean    body    **参数解释**：
    是否播放完整个视频，true表示播放完整个视频，false表示当场景文本/音频结束时，视频也同时不再播放。
    
    特殊取值：
    默认值为false
    
    **约束限制**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].video_config.loop_count
    optional    integer    body    **参数解释**：
    循环播放视频次数。
    
    特殊取值：
    * 0：表示不播放
    * -1：表示持续循环播放
    
    **约束限制**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].video_config.video_cover_url
    optional    string    body    **参数解释**：
    视频封面文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].video_config.video_sound
    optional    integer    body    **参数解释**：
    按照百分比，调整视频素材的音量，取值为0-100。
    
    特殊取值为0，表示不开启声音（默认值）。
    
    **约束限制**：
    不涉及。
  --scene_scripts.[N].layer_config.[N].video_config.video_url
    optional    string    body    **参数解释**：
    视频文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].model_asset_id
    optional    string    body    **参数解释**：
    数字人模型资产ID，可以从资产库中查询。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及
  --scene_scripts.[N].script_description
    optional    string    body    **参数解释**：
    剧本描述。
    **约束限制**：
    该字段无需填写。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].script_id
    optional    string    body    **参数解释**：
    剧本ID。
    **约束限制**：
    该字段无需填写。
    **取值范围**：
    字符长度1-64位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].script_name
    optional    string    body    **参数解释**：
    剧本名称。
    **约束限制**：
    该字段必须填写。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].shoot_scripts.[N].audio_config.asset_id
    optional    string    body    **参数解释**：
    插入音频资产的资产id，外部资产信息无需填写。若填写，可以从资产库中查询。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].shoot_scripts.[N].audio_config.audio_url
    optional    string    body    **参数解释**：
    音频URL。
    **约束限制**：
    仅支持MP3格式，大小<100MB。输出会自动转化为单声道16KHZ采样。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].shoot_scripts.[N].audio_config.subtitle_url
    optional    string    body    **参数解释**：
    音频对应的字幕文件URL。
    **约束限制**：
    仅SRT格式，大小<1MB。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].shoot_scripts.[N].relation_product.product_id
    optional    string    body    关联商品ID。如果配置，则段落切换回调中会携带该信息。美团平台对应goodsId
  --scene_scripts.[N].shoot_scripts.[N].relation_product.product_title
    optional    string    body    关联商品标题/名称。如果配置，则段落切换回调中会携带该信息。美团平台对应goodsTitle
  --scene_scripts.[N].shoot_scripts.[N].sequence_no
    optional    integer    body    **参数解释**：
    剧本序号。
    **约束限制**：
    不涉及
  --scene_scripts.[N].shoot_scripts.[N].text_config.text
    optional    string    body    **参数解释**：
    台词脚本。支持两种模式，纯文本模式和标签模式。
    - 纯文本模式：使用方法，如“大家好，我是人工智大家，是个虚拟主播”。
    - 标签模式：SSML标签的详细定义请参考[文本驱动SSML定义](metastudio_02_0038.xml)。
    
    **约束限制**：
    不含SSML标签字符数最长10000个字符。
    **取值范围**：
    字符长度0-131072位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].shoot_scripts.[N].title
    optional    string    body    **参数解释**：
    段落标题。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].voice_config.pitch
    optional    integer    body    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  --scene_scripts.[N].voice_config.speed
    optional    integer    body    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  --scene_scripts.[N].voice_config.voice_asset_id
    optional    string    body    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --scene_scripts.[N].voice_config.volume
    optional    integer    body    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  --shared_config.allowed_project_ids.[N]
    optional    array<string>    body    **参数解释**：
    允许访问本资产的租户列表。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    最大支持100个租户，重复的记录会被忽略。
    租户ID填写project_id，字符长度1-64位。
    **默认取值**：
    不涉及。
  --shared_config.expire_time
    optional    string    body    **参数解释**：
    共享过期时间。空表示永久不过期。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    格式遵循：RFC 3339，示例“2021*01*10T08:43:17Z”。
    **取值范围**：
    字符长度0-20位
    **默认取值**：
    不涉及。
  --shared_config.shared_state
    optional    string    body    **参数解释**：
    共享状态。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    * PUBLISHED：发布。模板可用。
    * DRAFT：草稿。编辑态，仅拥有者可访问。
    * REVIEW：审核态。不可编辑，仅拥有者/审核人员可查看。
    
    **默认取值**：
    不涉及。
  --shared_config.shared_type
    optional    string    body    **参数解释**：
    共享类型。
    **约束限制**：
    该配置仅用于模板
    **取值范围**：
    * PRIVATE：私有，仅本租户可访问。
    * PUBLIC：公开，所有租户可访问。当前仅提供系统资产可公开访问。
    * SHARED：共享，指定租户可访问。拥有者指定租户可访问。
    
    **默认取值**：
    不涉及。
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

执行 `hcloud MetaStudio UpdateSmartLiveRoom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateSmartLiveRoom --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_model_asset_ids": [
      {}
    ],
    "co_streamer_config": {
      "streamer_action": "SILENCE",
      "voice_config": {
        "pitch": 0,
        "speed": 0,
        "voice_asset_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
        "volume": 0
      }
    },
    "interaction_config": {
      "ignore_current_sentence": true,
      "play_type": "INSERT"
    },
    "interaction_rules": [
      {}
    ],
    "live_event_callback_config": {
      "auth_type": "NONE",
      "callback_event_type": [
        {}
      ],
      "is_inheritance_platform_callback": true,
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
    "priv_data": "string",
    "relation_live_platform_info": {
      "live_id": "string",
      "platform_id": "string"
    },
    "review_config": {
      "no_need_review": true
    },
    "room_description": "课件",
    "room_name": "大自然的传说",
    "room_type": "NORMAL",
    "rtc_callback_config": {
      "rtc_callback_event_type": [
        {}
      ]
    },
    "scene_scripts": [
      {
        "background_config": [
          {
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
          }
        ],
        "dh_id": "b5ec8585fb42699cc9b1bac87787d3a7c",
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
        "script_description": "课件",
        "script_id": "string",
        "script_name": "大自然的传说",
        "shoot_scripts": [
          {
            "audio_config": {
              "asset_id": "string",
              "audio_url": "string",
              "subtitle_url": "string"
            },
            "relation_product": {
              "product_id": "string",
              "product_title": "string"
            },
            "sequence_no": 1,
            "text_config": {
              "text": "string"
            },
            "title": "string"
          }
        ],
        "voice_config": {
          "pitch": 0,
          "speed": 0,
          "voice_asset_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
          "volume": 0
        }
      }
    ],
    "shared_config": {
      "allowed_project_ids": [
        {}
      ],
      "expire_time": "string",
      "shared_state": "PUBLISHED",
      "shared_type": "PRIVATE"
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
hcloud MetaStudio UpdateSmartLiveRoom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  room_name
    string    **参数解释**：
    直播间名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  room_description
    string    **参数解释**：
    直播间描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  room_type
    string    **参数解释**：
    直播间类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NORMAL：普通直播间，直播间一直存在，可以反复开播
    * TEMP：临时直播间，直播任务结束后自动清理直播间。
    * TEMPLATE：直播间模板。
  scene_scripts.[N].script_id
    string    **参数解释**：
    剧本ID。
    **约束限制**：
    该字段无需填写。
    **取值范围**：
    字符长度1-64位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].script_name
    string    **参数解释**：
    剧本名称。
    **约束限制**：
    该字段必须填写。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].script_description
    string    **参数解释**：
    剧本描述。
    **约束限制**：
    该字段无需填写。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].dh_id
    string    **参数解释**：
    数字人ID。对应形象和音色组合。
    **约束限制**：
    该字段暂未启用，无需填写。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].model_asset_id
    string    **参数解释**：
    数字人模型资产ID，可以从资产库中查询。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及
  scene_scripts.[N].voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  scene_scripts.[N].voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  scene_scripts.[N].voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  scene_scripts.[N].background_config.[N].background_type
    string    **参数解释**：
    背景类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * IMAGE：图片背景，指定图片用作分身数字人背景。
    * COLOR：纯色背景，指定颜色RGB值作为分身数字人背景。
    
    **默认取值**：
    不涉及
  scene_scripts.[N].background_config.[N].background_config
    string    **参数解释**：
    背景文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    * background_type=IMAGE时需要填写。
    
    **取值范围**：
    字符长度1-2048位
    **默认取值**：
    不涉及。
  scene_scripts.[N].background_config.[N].background_color_config
    string    **参数解释**：
    纯色背景的RGB颜色值。
    **约束限制**：
    background_type=COLOR时需要填写。
    **取值范围**：
    字符长度0-16位
  scene_scripts.[N].background_config.[N].background_asset_id
    string    **参数解释**：
    背景资产ID。
    > 背景是背景图片时，填图片资产ID。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  scene_scripts.[N].background_config.[N].background_image_config.dx
    integer    **参数解释**：
    背景图片左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即dx <= 0，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  scene_scripts.[N].background_config.[N].background_image_config.dy
    integer    **参数解释**：
    背景图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
     需要保证背景图片要铺满画布。即dy <= 0，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  scene_scripts.[N].background_config.[N].background_image_config.width
    integer    **参数解释**：
    背景图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。即width > 1080，并且横屏时dx + width >=1920，竖屏时dx + width >=1080。
  scene_scripts.[N].background_config.[N].background_image_config.height
    integer    **参数解释**：
    背景图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    需要保证背景图片要铺满画布。height> 1080，并且横屏时dy + height >=1080，竖屏时dy + height >=1920。
  scene_scripts.[N].layer_config.[N].layer_type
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
  scene_scripts.[N].layer_config.[N].asset_id
    string    **参数解释**：
    图层所需资产的资产id，外部资产信息无需填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  scene_scripts.[N].layer_config.[N].group_id
    string    **参数解释**：
    多场景素材编组。同一group_id的素材，在应用全局时共享位置信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  scene_scripts.[N].layer_config.[N].sequence_no
    integer    **参数解释**：
    播放到对应的段落，显示对应的图层。该字段向前兼容，可以不填，字段可选。
    只支持直播业务。
    **约束限制**：
    段落sequence_no。
    **默认取值**：
    不涉及。
  scene_scripts.[N].layer_config.[N].position.dx
    integer    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  scene_scripts.[N].layer_config.[N].position.dy
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  scene_scripts.[N].layer_config.[N].position.layer_index
    integer    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  scene_scripts.[N].layer_config.[N].size.width
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  scene_scripts.[N].layer_config.[N].size.height
    integer    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  scene_scripts.[N].layer_config.[N].rotation.angle
    integer    **参数解释**：
    旋转角度。
    **取值范围**：
    角度范围0-360度。
    **默认取值**：
    0度。
    **约束限制**：
    以素材中心点旋转。
    视频素材不支持旋转
  scene_scripts.[N].layer_config.[N].image_config.image_url
    string    **参数解释**：
    图片文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及
  scene_scripts.[N].layer_config.[N].video_config.video_url
    string    **参数解释**：
    视频文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].layer_config.[N].video_config.video_cover_url
    string    **参数解释**：
    视频封面文件的URL。
    **约束限制**：
    * 仅直播支持外部URL，其他业务通过资产库查询获取，不支持外部URL。
    **取值范围**：
    字符长度1-2048位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].layer_config.[N].video_config.loop_count
    integer    **参数解释**：
    循环播放视频次数。
    
    特殊取值：
    * 0：表示不播放
    * -1：表示持续循环播放
    
    **约束限制**：
    不涉及。
  scene_scripts.[N].layer_config.[N].video_config.video_sound
    integer    **参数解释**：
    按照百分比，调整视频素材的音量，取值为0-100。
    
    特殊取值为0，表示不开启声音（默认值）。
    
    **约束限制**：
    不涉及。
  scene_scripts.[N].layer_config.[N].video_config.is_play_the_entire_video
    boolean    **参数解释**：
    是否播放完整个视频，true表示播放完整个视频，false表示当场景文本/音频结束时，视频也同时不再播放。
    
    特殊取值：
    默认值为false
    
    **约束限制**：
    不涉及。
  scene_scripts.[N].layer_config.[N].text_config.text_context
    string    **参数解释**：
    文字图层的文本，内容需做Base64编码。
    
    示例：若想添加文字水印“测试文字水印”，那么text_context的值为：5rWL6K+V5paH5a2X5rC05Y2w
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-1024位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].layer_config.[N].text_config.font_name
    string    字体。当前支持的字体请参考[服务支持的字体](metastudio_02_0041.xml)
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位
  scene_scripts.[N].layer_config.[N].text_config.font_size
    integer    **参数解释**：
    字体大小（像素）。接口的取值范围为0-120，实际业务使用的取值范围要求为4-120，请以业务实际使用要求为准。
    
    **约束限制**：
    不涉及。
  scene_scripts.[N].layer_config.[N].text_config.font_color
    string    **参数解释**：
    字体颜色。RGB颜色值。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-16位
  scene_scripts.[N].shoot_scripts.[N].sequence_no
    integer    **参数解释**：
    剧本序号。
    **约束限制**：
    不涉及
  scene_scripts.[N].shoot_scripts.[N].title
    string    **参数解释**：
    段落标题。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].shoot_scripts.[N].text_config.text
    string    **参数解释**：
    台词脚本。支持两种模式，纯文本模式和标签模式。
    - 纯文本模式：使用方法，如“大家好，我是人工智大家，是个虚拟主播”。
    - 标签模式：SSML标签的详细定义请参考[文本驱动SSML定义](metastudio_02_0038.xml)。
    
    **约束限制**：
    不含SSML标签字符数最长10000个字符。
    **取值范围**：
    字符长度0-131072位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].shoot_scripts.[N].audio_config.asset_id
    string    **参数解释**：
    插入音频资产的资产id，外部资产信息无需填写。若填写，可以从资产库中查询。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].shoot_scripts.[N].audio_config.audio_url
    string    **参数解释**：
    音频URL。
    **约束限制**：
    仅支持MP3格式，大小<100MB。输出会自动转化为单声道16KHZ采样。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].shoot_scripts.[N].audio_config.subtitle_url
    string    **参数解释**：
    音频对应的字幕文件URL。
    **约束限制**：
    仅SRT格式，大小<1MB。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  scene_scripts.[N].shoot_scripts.[N].relation_product.product_id
    string    关联商品ID。如果配置，则段落切换回调中会携带该信息。美团平台对应goodsId
  scene_scripts.[N].shoot_scripts.[N].relation_product.product_title
    string    关联商品标题/名称。如果配置，则段落切换回调中会携带该信息。美团平台对应goodsTitle
  interaction_config.play_type
    string    播放类型。
    - APPEND：追加，放置在场景播放队列尾部
    - INSERT： 插入，在两个音频文件，或者文本句末添加。
    - PLAY_NOW : 立即插入，收到指令后，立即播放，无需等待句末。
  interaction_config.ignore_current_sentence
    boolean    忽略互动回复中断句子后半句不再播放。用于立即中断场景。默认不忽略。
  interaction_rules.[N]
    array<string>    直播使用互动规则配置信息
  play_policy.repeat_count
    integer    **参数解释**：
    剧本重复播放次数。
    * -1：表示持续重复，直至人工停止。
    * 0：表示不重复，仅执行一次。
    * 其他值n：实际运行次数为n+1次。
    
    **约束限制**：
    不涉及。
  play_policy.auto_play_script
    boolean    **参数解释**：
    是否自动播放剧本。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：服务完成任务初始化后，自动播放剧本。
    * false：服务完成任务初始化后，等待信号后再开始播放剧本。
  play_policy.play_mode
    string    **参数解释**：
    驱动方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    * TEXT：文本驱动，即通过TTS合成语音。
    * AUDIO：语音驱动。
    * NO_PRESET：无预置剧本，人工控制模式。
  play_policy.random_play_mode
    string    **参数解释**：
    随机播报模式。
    **约束限制**：
    从第二轮播报开始随机。
    **取值范围**：
    * NONE：不启动随机播报。
    * SCENE：按场景随机播报。场景内段落按顺序播报。
    * SCRIPT_ITEM：按段落随机播报。场景按顺序播报。
    * SCENE_AND_SCRIPT_ITEM：场景和段落都随机播报。
  play_policy.need_independent_capture_client
    boolean    **参数解释**：
    是否需要独立采集端。用于客户端播放与命令分离场景。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：分配CAPTURE、PLAYER两个RTC用户。
    * false：仅分配PLAYER一个RTC用户。
  play_policy.live_exit_config.max_live_duration
    integer    **参数解释**：
    最大直播时长。单位小时。
    此数值配置为n，则标识起播后n小时后触发停止直播逻辑。
    当前数值最大为168（一周），特殊的，0表示不限时。
    **约束限制**：
    停止直播逻辑配置为立即停止则直播停止误差在5分钟之内。其他逻辑则加上处理时长。
    **默认取值**：
    不设置则表示不限时。
  play_policy.live_exit_config.auto_stop_mode
    string    **参数解释**：
    自动停止直播模式。
    * FORCE_EXIT：立即强制停止，不做其他逻辑处理。
    * SEGMENT_END:等待段落结束停止。
    * SCENE_END：等待场景结束停止。
    * SCRIPT_END：等待剧本结束停止。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则表示FORCE_EXIT。
  play_policy.live_exit_config.max_exception_waiting_duration
    integer    **参数解释**：
    最大异常等待时长。单位分钟。 
    此数值配置为n，则标识检测到异常n分钟后触发立即停止直播逻辑。
    当前数值最大为60（1小时），特殊的，0表示不限时。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则为系统默认值，当前为3分钟，默认值可能会根据服务运行状态进行少许调整。
  play_policy.is_rewrite_delay
    boolean    **参数解释**：
    动态编辑未播放剧本是否需要下一轮生效。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：下一轮生效。
    * false：马上生效。
    **默认取值**：
    false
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
  output_urls.[N]
    array<string>    **参数解释**：
    RTMP视频推流第三方直播平台地址。
    > 直播过程中刷新地址，需要调用COMMAND命令REFRESH_OUTPUT_URL。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前仅支持一条RTMP出流地址。
    **默认取值**：
    不涉及。
  stream_keys.[N]
    array<string>    **参数解释**：
    RTMP视频推流第三方直播平台流密钥，与推流地址对应。
    > 直播过程中刷新地址，需要调用COMMAND命令REFRESH_OUTPUT_URL。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前仅支持一条RTMP出流地址。
    **默认取值**：
    不涉及。
  backup_model_asset_ids.[N]
    array<string>    **参数解释**：
    主播轮换时备选主播数字人资产ID（仅形象资产，不包含声音）。
    
    **约束限制**：
    不涉及
    **取值范围**：
    当前最大支持5个备选主播。
    数字人资产ID，字符长度0-64位。
    **默认取值**：
    不涉及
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
  live_event_callback_config.is_inheritance_platform_callback
    boolean    **参数解释**：
    是否继承直播平台回调配置，默认true
    **约束限制**：
    不涉及。
    **取值范围**：
    true：继承直播平台callback配置
    false：不继承直播平台callback配置
    **默认取值**：
    false
  rtc_callback_config.rtc_callback_event_type.[N]
    array<string>    回调的直播事件类型
    * LIVE_PROGRESS，直播剧本进度通知
    * REPLY_COMMAND_FINISH， 回复播放完成通知
  review_config.no_need_review
    boolean    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  shared_config.shared_type
    string    **参数解释**：
    共享类型。
    **约束限制**：
    该配置仅用于模板
    **取值范围**：
    * PRIVATE：私有，仅本租户可访问。
    * PUBLIC：公开，所有租户可访问。当前仅提供系统资产可公开访问。
    * SHARED：共享，指定租户可访问。拥有者指定租户可访问。
    
    **默认取值**：
    不涉及。
  shared_config.shared_state
    string    **参数解释**：
    共享状态。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    * PUBLISHED：发布。模板可用。
    * DRAFT：草稿。编辑态，仅拥有者可访问。
    * REVIEW：审核态。不可编辑，仅拥有者/审核人员可查看。
    
    **默认取值**：
    不涉及。
  shared_config.expire_time
    string    **参数解释**：
    共享过期时间。空表示永久不过期。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    格式遵循：RFC 3339，示例“2021*01*10T08:43:17Z”。
    **取值范围**：
    字符长度0-20位
    **默认取值**：
    不涉及。
  shared_config.allowed_project_ids.[N]
    array<string>    **参数解释**：
    允许访问本资产的租户列表。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    最大支持100个租户，重复的记录会被忽略。
    租户ID填写project_id，字符长度1-64位。
    **默认取值**：
    不涉及。
  view_mode
    string    **参数解释**：
    横竖屏类型。
    **约束限制**：
    用户无需填写，通过video_config中分辨率判断
    **取值范围**：
    * LANDSCAPE：横屏。
    * VERTICAL： 竖屏。
  co_streamer_config.voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  co_streamer_config.voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  co_streamer_config.voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  co_streamer_config.voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  co_streamer_config.streamer_action
    string    **参数解释**：
    助播出声时主播行为设置。
    **约束限制**：
    不涉及
    **取值范围**：
    * SILENCE：静默
    * VOLUME_DOWN：音量降低
    
    **默认取值**：
    不涉及。
  priv_data
    string    **参数解释**：
    匹配值私有数据，用户填写，原样带回。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-8192
    **默认取值**：
    不涉及。
  room_id
    string    直播间ID
  relation_live_platform_info.platform_id
    string    直播平台ID。
  relation_live_platform_info.platform
    string    直播平台。美团填写meituan
  relation_live_platform_info.account
    string    授权账号信息。
    美团平台对应：opBizCode
  relation_live_platform_info.live_id
    string    直播ID。如果配置，则段落切换回调中会携带该信息。
    美团对应liveId
  create_time
    string    直播间创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  update_time
    string    直播间更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  cover_url
    string    直播间封面图URL
  thumbnail
    string    直播间封面图新URL
  room_state
    string    直播间配置状态。
    - ENABLE: 直播间正常可用。
    - DISABLE： 直播间不可用。不可用原因在error_info中说明。
    - BLOCKED：直播间被冻结。冻结原因在error_info中说明。
  confirm_state
    string    直播间确认状态。此状态仅用于特定用户需要人工确认场景。
    - UNCONFIRM: 未确认
    - CONFIRMED：已确认
    - REJECT： 拒绝
  script_version
    string    直播间剧本版本。调用update接口即更新版本。使用时间戳。
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_model_asset_ids": [
    "string"
  ],
  "co_streamer_config": "string",
  "interaction_config": {
    "ignore_current_sentence": true,
    "play_type": "INSERT"
  },
  "interaction_rules": [
    {
      "enabled": true,
      "event_type": 0,
      "hit_condition": {
        "priority": 0,
        "relation": "AND",
        "tags": [
          {
            "match": "EQUAL",
            "operation": "SUM",
            "tag": "string",
            "value": "string"
          }
        ]
      },
      "review_config": {
        "no_need_review": true
      },
      "rule_index": "string",
      "rule_name": "string",
      "trigger": {
        "extra_layer_config": "string",
        "layer_config": "string",
        "play_type": "PLAY_NOW",
        "reply_audios": [
          {
            "audio_name": "string",
            "audio_url": "string"
          }
        ],
        "reply_mode": "SYSTEM_REPLY",
        "reply_order": "RANDOM",
        "reply_role": "STREAMER",
        "reply_texts": [
          "string"
        ],
        "robot_id": "e37a28485f684769aa537466e719629d",
        "time_window": 0
      }
    }
  ],
  "live_event_callback_config": {
    "auth_type": "NONE",
    "callback_event_type": [
      "string"
    ],
    "key": "string",
    "live_event_type_callback_url": "string"
  },
  "output_urls": [
    "string"
  ],
  "play_policy": "string",
  "priv_data": "string",
  "review_config": {
    "no_need_review": true
  },
  "room_description": "课件",
  "room_name": "大自然的传说",
  "room_type": "NORMAL",
  "rtc_callback_config": {
    "rtc_callback_event_type": [
      "string"
    ]
  },
  "scene_scripts": [
    {
      "background_config": [
        "string"
      ],
      "dh_id": "b5ec8585fb42699cc9b1bac87787d3a7c",
      "layer_config": [
        "string"
      ],
      "model_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7a",
      "script_description": "课件",
      "script_id": "string",
      "script_name": "大自然的传说",
      "shoot_scripts": [
        "string"
      ],
      "voice_config": "string"
    }
  ],
  "shared_config": "string",
  "stream_keys": [
    "string"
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
