# UpdateDigitalAsset

该接口用于更新资产库中的媒体资产信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-assets/{{asset_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_id
    required    string    path    资产ID。
  --asset_description
    optional    string    body    **参数解释**：
    资产描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用中英文字符，字符长度0-4096位。
    **默认取值**：
    不涉及。
  --asset_extra_meta.audio_meta.audio_bit_rate
    optional    integer    body    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.audio_meta.audio_channels
    optional    integer    body    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.audio_meta.audio_codec
    optional    string    body    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  --asset_extra_meta.audio_meta.duration
    optional    integer    body    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.audio_meta.error_info.error_code
    optional    string    body    错误码。
  --asset_extra_meta.audio_meta.error_info.error_msg
    optional    string    body    错误描述。
  --asset_extra_meta.audio_meta.sample
    optional    integer    body    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_duration
    optional    number    body    动作时长
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_en
    optional    string    body    原子动作英文名称。
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_zh
    optional    string    body    原子动作中文名称。
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].catalog
    optional    string    body    动作分类名称。
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].file_name
    optional    string    body    样例视频文件名，最大长度256，最小长度1。
  --asset_extra_meta.human_model_2d_meta.action_tag_map.[N].tag
    optional    string    body    动作标签。
  --asset_extra_meta.human_model_2d_meta.device_names.[N]
    optional    array<string>    body    **参数解释**：
    已执行编译任务设备类型列表。
    **约束限制**：
    支持走动的数字人，当前仅用于视频制作，不能用于直播和智能交互
    **取值范围**：
    设备名称列表最多16个。
    设备名称字符长度1-64位。
    **默认取值**：
    false
  --asset_extra_meta.human_model_2d_meta.is_action_editable
    optional    boolean    body    **参数解释**：
    分身数字人的动作是否可编辑
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 动作可编辑
    * false: 动作不可编辑
  --asset_extra_meta.human_model_2d_meta.is_flexus
    optional    boolean    body    是否是Flexus版本分身数字人。
  --asset_extra_meta.human_model_2d_meta.is_live_copy
    optional    boolean    body    **参数解释**：
    是否是直播间复刻任务
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 是直播间复刻任务
    * false: 不是直播间复刻任务
  --asset_extra_meta.human_model_2d_meta.is_real_background
    optional    boolean    body    **参数解释**：
    是否是实景分身数字人
    **约束限制**：
    实景分身数字人不做背景替换。
    **取值范围**：
    * true: 实景分身数字人
    * false: 普通分身数字人，不带背景。
  --asset_extra_meta.human_model_2d_meta.is_with_action_library
    optional    boolean    body    分身数字人是否带原子动作库。
    > * 带原子动作库的分身数字人可做动作编排。
  --asset_extra_meta.human_model_2d_meta.model_resolution
    optional    string    body    **参数解释**：
    分身数字人模型分辨率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  --asset_extra_meta.human_model_2d_meta.model_version
    optional    string    body    **参数解释**：
    分身数字人模型版本
    **约束限制**：
    不涉及
    **取值范围**：
    * V2: V2版本模型
    * V3：V3版本模型
    * V3_2：V3.2版本模型
    * V3_3：V3.3版本模型
  --asset_extra_meta.human_model_2d_meta.support_live
    optional    boolean    body    **参数解释**：
    是否支持直播
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持直播
    * false: 不支持直播。
  --asset_extra_meta.human_model_2d_meta.voice_asset_id
    optional    string    body    形象关联的声音资产ID。
  --asset_extra_meta.image_meta.codec
    optional    string    body    **参数解释**：
    图片编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  --asset_extra_meta.image_meta.duration
    optional    integer    body    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.image_meta.error_info.error_code
    optional    string    body    错误码。
  --asset_extra_meta.image_meta.error_info.error_msg
    optional    string    body    错误描述。
  --asset_extra_meta.image_meta.frame_rate
    optional    string    body    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  --asset_extra_meta.image_meta.height
    optional    integer    body    **参数解释**：
    图片高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  --asset_extra_meta.image_meta.mode
    optional    string    body    **参数解释**：
    图片形态。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及。
  --asset_extra_meta.image_meta.size
    optional    integer    body    **参数解释**：
    图片大小。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  --asset_extra_meta.image_meta.width
    optional    integer    body    **参数解释**：
    图片宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  --asset_extra_meta.material_meta.components.[N].component_desc
    optional    string    body    素材组件描述。
  --asset_extra_meta.material_meta.components.[N].component_name
    optional    string    body    素材组件名称。
  --asset_extra_meta.material_meta.components.[N].component_type
    optional    string    body    素材组件类型。
    * CLOTHES：衣服
    * PANTS：裤子
    * SHOES：鞋子
    * HAIR：头发
    * EYELASH：睫毛
    * EYEBROW：眉毛
  --asset_extra_meta.ppt_meta.auto_analysis
    optional    boolean    body    **参数解释**：
    PPT是否需要自动解析。
    **约束限制**：
    部分过于复杂的PPT或压缩比过高的PPT可能无法解析。
    超过50页PPT仅转换50页
    转换的图片无法保证完全还原，需要自行确认。
    **取值范围**：
    * true: 自动解析
    * false: 无需解析
  --asset_extra_meta.ppt_meta.error_info.error_code
    optional    string    body    错误码。
  --asset_extra_meta.ppt_meta.error_info.error_msg
    optional    string    body    错误描述。
  --asset_extra_meta.ppt_meta.page_count
    optional    integer    body    **参数解释**：
    PPT页面总数。
    **约束限制**：
    不涉及
  --asset_extra_meta.ppt_meta.pages.[N].file_id
    optional    string    body    **参数解释**：
    页面对应图片文件ID。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --asset_extra_meta.ppt_meta.pages.[N].page_content
    optional    string    body    **参数解释**：
    页面对应图片文件ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-2048位
    **默认取值**：
    不涉及。
  --asset_extra_meta.ppt_meta.pages.[N].page_no
    optional    integer    body    **参数解释**：
    页面编号。
    **约束限制**：
    不涉及
  --asset_extra_meta.ppt_meta.ppt_analysis_status
    optional    string    body    **参数解释**：
    PPT解析状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * INITIALIZE：初始
    * WAITING：等待
    * CONVERTING：解析中
    * FAILED：失败
    * SUCCEEDED：成功
    * CANCELED：取消
    
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.audio_bit_rate
    optional    integer    body    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.audio_channels
    optional    integer    body    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.audio_codec
    optional    string    body    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.duration
    optional    integer    body    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.error_info.error_code
    optional    string    body    错误码。
  --asset_extra_meta.video_meta.error_info.error_msg
    optional    string    body    错误描述。
  --asset_extra_meta.video_meta.frame_rate
    optional    string    body    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.height
    optional    integer    body    **参数解释**：
    视频画面高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.mode
    optional    string    body    **参数解释**：
    横向画面或纵向画面。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.sample
    optional    integer    body    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.video_bit_rate
    optional    integer    body    **参数解释**：
    视频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.video_codec
    optional    string    body    **参数解释**：
    视频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.video_transcoding_status
    optional    string    body    **参数解释**：
    视频转码状态。
    **约束限制**：
    用户无需填写，系统自行填写。
    **取值范围**：
    * WAITING：等待
    * TRANSCODING：转码中
    * FAILED：失败
    * SUCCEEDED：成功
    
    **默认取值**：
    不涉及
  --asset_extra_meta.video_meta.width
    optional    integer    body    **参数解释**：
    视频画面宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  --asset_extra_meta.voice_model_meta.age
    optional    string    body    音色年龄段：青年、中年、老年
  --asset_extra_meta.voice_model_meta.external_voice_meta.provider
    optional    string    body    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：华为云EI TTS
    * MOBVOI：出门问问 TTS
    * AUDIOX：逻辑智能 TTS
    * SINOVOICE：捷通华声 TTS
    * DATABAKER：标贝 TTS
    * AISPEECH：思必驰 TTS
  --asset_extra_meta.voice_model_meta.is_enhance_rhythm
    optional    boolean    body    是否增强韵律
  --asset_extra_meta.voice_model_meta.is_flexus
    optional    boolean    body    是否是Flexus版本声音。
  --asset_extra_meta.voice_model_meta.is_realtime_voice
    optional    boolean    body    **参数解释**：
    该音色是否支持实时合成。
    **约束限制**：
    支持实时合成的音色，可以用于直播和智能交互场景。否则只能用于视频制作。
    **取值范围**：
    * true: 支持实时合成
    * false: 不支持实时合成
  --asset_extra_meta.voice_model_meta.is_support_thai_auto_split
    optional    boolean    body    是否支持泰语文本自动分句。
  --asset_extra_meta.voice_model_meta.is_support_vc_process
    optional    boolean    body    是否支持vc。
  --asset_extra_meta.voice_model_meta.language
    optional    string    body    **参数解释**：
    声音语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知
    * CN：中文
    * EN：英文
    * GER：德语
    * fr：法语
    * Kr：韩语
    * por：葡萄牙语
    * JPN：日语
    * Ita：意大利语
    * ESP：西班牙语
    * DBH：东北话
    * GT：港台
    * GXH：广西话
    * HBH：湖北话
    * SXH：陕西话
    * SCH：四川话
    * YY：粤语
    * Russian: 俄罗斯语
    * Filipino: 菲律宾语
    * Dutch: 荷兰语
    * Indonesian: 印尼语
    * Vietnamese: 越南语
    * Arabic: 阿拉伯语
    * Turkish: 土耳其语
    * Malay: 马来语
    * Thai: 泰语
    * Finnish: 芬兰语
  --asset_extra_meta.voice_model_meta.languages.[N]
    optional    array<string>    body    **参数解释**：
    声音语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知
    * CN：中文
    * EN：英文
    * GER：德语
    * fr：法语
    * Kr：韩语
    * por：葡萄牙语
    * JPN：日语
    * Ita：意大利语
    * ESP：西班牙语
    * DBH：东北话
    * GT：港台
    * GXH：广西话
    * HBH：湖北话
    * SXH：陕西话
    * SCH：四川话
    * YY：粤语
    * Russian: 俄罗斯语
    * Filipino: 菲律宾语
    * Dutch: 荷兰语
    * Indonesian: 印尼语
    * Vietnamese: 越南语
    * Arabic: 阿拉伯语
    * Turkish: 土耳其语
    * Malay: 马来语
    * Thai: 泰语
    * Finnish: 芬兰语
  --asset_extra_meta.voice_model_meta.model_type
    optional    string    body    **参数解释**：
    声音资产类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * COMMON：通用情感模型
    * CLONE：语音克隆模型
  --asset_extra_meta.voice_model_meta.order
    optional    integer    body    **参数解释**：
    展示顺序。
    **约束限制**：
    不涉及。
  --asset_extra_meta.voice_model_meta.sex
    optional    string    body    **参数解释**：
    声音性别。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知性别声音
    * MALE：男性声音
    * FEMALE：女性声音
  --asset_extra_meta.voice_model_meta.speed_ratio
    optional    number    body    **参数解释**：
    语速缩放比例。
    **约束限制**：
    不涉及
  --asset_extra_meta.voice_model_meta.style
    optional    string    body    风格参考
  --asset_extra_meta.voice_model_meta.voice_capability.conversion_rate
    optional    number    body    **参数解释**：
    合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  --asset_extra_meta.voice_model_meta.voice_capability.conversion_rate_en
    optional    number    body    **参数解释**：
    英语的合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_break_strength
    optional    boolean    body    **参数解释**：
    该声音是否支持韵律。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持韵律
    * false: 不支持韵律
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_break_time
    optional    boolean    body    **参数解释**：
    该声音是否支持停顿。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持停顿
    * false: 不支持停顿
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme
    optional    boolean    body    **参数解释**：
    该声音是否支持中文多音字。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持中文多音字
    * false: 不支持中文多音字
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme_en
    optional    boolean    body    **参数解释**：
    该声音是否支持英文音标。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持英文音标
    * false: 不支持英文音标
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_prosody
    optional    boolean    body    **参数解释**：
    该声音是否支持局部语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持局部语速
    * false: 不支持局部语速
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_speed
    optional    boolean    body    **参数解释**：
    该声音是否支持全局语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持全局语速
    * false: 不支持全局语速
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_srt
    optional    boolean    body    是否支持生成STR字幕文件。
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_say_as
    optional    boolean    body    **参数解释**：
    该声音是否支持SSML的say-as标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的say-as标签
    * false: 不支持SSML的say-as标签
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_sub
    optional    boolean    body    **参数解释**：
    该声音是否支持SSML的sub标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的sub标签
    * false: 不支持SSML的sub标签
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_voice_cache
    optional    boolean    body    是否支持缓存。
  --asset_extra_meta.voice_model_meta.voice_capability.is_support_word
    optional    boolean    body    **参数解释**：
    该声音是否支持连读。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持连读
    * false: 不支持连读
  --asset_extra_meta.voice_model_meta.volume_ratio
    optional    number    body    **参数解释**：
    音量缩放比例。
    **约束限制**：
    不涉及
  --asset_name
    optional    string    body    **参数解释**：
    资产名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用中英文字符，字符长度0-256位。
    **默认取值**：
    不涉及。
  --asset_order
    optional    integer    body    **参数解释**：
    用于console控制台展示顺序。
    如果取值相同，则默认最新的排在前面。
    **约束限制**：
    不涉及
    **默认取值**：
    不涉及
  --asset_state
    optional    string    body    **参数解释**：
    资产状态。
    **约束限制**：
    租户仅能激活或取消激活资产，其他状态由系统自动更新。
    **取值范围**：
    * UNACTIVED：取消激活。未激活的资产不可用于其他业务
    * ACTIVED：激活。激活后的资产可用于其他业务
    * WAITING_DELETE：资产将被下线(激活状态资产可用、管理员可用)
    
    **默认取值**：
    不涉及。
  --asset_type
    optional    string    body    **参数解释**：
    资产类型。
    **约束限制**：
    VOICE_MODEL，HUMAN_MODEL_2D 普通用户均无法上传。
    **取值范围**：
    公共资产类型：
    * VOICE_MODEL：音色模型
    * VIDEO：视频文件
    * IMAGE：图片文件
    * PPT：幻灯片文件
    * MUSIC: 音乐
    * AUDIO: 音频
    * COMMON_FILE：通用文件
    
    分身数字人资产：
    * HUMAN_MODEL_2D: 分身数字人模型
    * BUSINESS_CARD_TEMPLET: 数字人名片模板
    
    **默认取值**：
    不涉及。
  --auto_operation_config.[N].operation
    optional    string    body    BLOCK: 冻结
    DELETE：删除
  --auto_operation_config.[N].operation_time
    optional    string    body    资源过期时间，格式遵循：RFC 3339 如"2025-01-10T00:00:00Z"
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --shared_config.allowed_project_ids.[N]
    optional    array<string>    body    允许访问本资产的租户列表。
  --shared_config.expire_time
    optional    string    body    共享过期时间。默认过期时间为30天，即共享当天+30的23:59:59。
  --shared_config.shared_type
    optional    string    body    共享类型。
    * PRIVATE: 私有，仅本租户可访问。
    * PUBLIC: 公开，所有租户可访问。当前仅提供系统资产可公开访问。
    * SHARED：共享，指定租户可访问。拥有者指定租户可访问。
  --supported_service.[N]
    optional    array<string>    body    支持的业务类型。：
    * VIDEO_2D：分身数字人视频制作
    * LIVE_2D：分身数字人直播
    * CHAT_2D：分身数字人智能交互
  --system_properties.[N].action
    optional    string    body    **参数解释**：
    操作。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    * ADD：增加
    * DELETE：删除
    
    **默认取值**：
    不涉及
  --system_properties.[N].key
    optional    string    body    **参数解释**：
    系统属性条目。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    公共资产属性：
    * BACKGROUND_IMG：视频制作的背景图片。value设置成Yes
    * CREATED_BY_PLATFORM: 是否平台生成。
    * BACKGROUND_SCENE：视频制作的2D背景场景。value可选Horizontal（横屏）或者Vertical（竖屏）。
    * MEITUAN_MATERIAL_APPROVED: 美团平台已审核标识，value设置成YES。
    * IS_CONTROLLED: 是否管控。当前仅用于形象/声音资产。可取值YES。
    * LIVE_IS_AUTHORIZED：直播业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    * VIDEO_IS_AUTHORIZED：视频制作业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    * CHAT_IS_AUTHORIZED：智能交互业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    
    分身数字人资产属性：
    * MATERIAL_IMG：素材图片，用作图片图层。value设置成Yes，否则控制台视频制作、直播等界面的贴图区域，将无法看到此图片。
    * MATERIAL_VIDEO：素材视频，用作视频图层。value设置成Yes，否则控制台视频制作、直播等界面的视频区域，将无法看到此视频。
    * DIGITAL_HUMAN_2D_VIDEO：分身数字人视频。
    * BUSINESS_CARD_VIDEO：名片视频。
    * BUSSINESS_CARD_VIDEO：名片视频(过期)
    * PHOTO_VIDEO：照片数字人视频。
    
    **默认取值**：
    不涉及
  --system_properties.[N].value
    optional    string    body    **参数解释**：
    系统属性属性值。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    字符长度1-1024位
    **默认取值**
    不涉及
  --tags.[N]
    optional    array<string>    body    **参数解释**：
    标签列表。
    > 分身形象系统资产的tag定义如下：
    > - 行业：NEWS,BUSINESS,E-COMMERCE,MARKETING,KNOWLEDGE,EDUCATION,SPORTS
    > - 性别：MALE,FEMALE
    > - 姿势：FULL-BODY,HALF-BODY,STANDING,SITTING,WALKING
    > - 区域：ASIAN,WESTERN,MIDDLE-EASTERNER,AFRICAN,LATINO
    
    **约束限制**：
    不涉及
    **取值范围**：
    标签个数最大为50个。
    标签内容为中英文，字符长度0-128位。
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio UpdateDigitalAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateDigitalAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_description": "云笙的模型资产。",
    "asset_extra_meta": {
      "audio_meta": {
        "audio_bit_rate": 0,
        "audio_channels": 0,
        "audio_codec": "string",
        "duration": 0,
        "error_info": {
          "error_code": "string",
          "error_msg": "string"
        },
        "sample": 0
      },
      "human_model_2d_meta": {
        "action_tag_map": [
          {
            "action_duration": 2.3,
            "action_name_en": "Raise lest hand",
            "action_name_zh": "伸左手",
            "catalog": "节奏动作",
            "file_name": "a.jpg",
            "tag": "semantic_3_ref"
          }
        ],
        "device_names": [
          {}
        ],
        "is_action_editable": true,
        "is_flexus": true,
        "is_live_copy": true,
        "is_real_background": true,
        "is_with_action_library": true,
        "model_resolution": "1080P",
        "model_version": "V3",
        "support_live": true,
        "voice_asset_id": "8cb2f48a2cb006154794741933421100"
      },
      "image_meta": {
        "codec": "string",
        "duration": 0,
        "error_info": {
          "error_code": "string",
          "error_msg": "string"
        },
        "frame_rate": "string",
        "height": 0,
        "mode": "Horizontal",
        "size": 0,
        "width": 0
      },
      "material_meta": {
        "components": [
          {
            "component_desc": "string",
            "component_name": "string",
            "component_type": "CLOTHES"
          }
        ]
      },
      "ppt_meta": {
        "auto_analysis": true,
        "error_info": {
          "error_code": "string",
          "error_msg": "string"
        },
        "page_count": 10,
        "pages": [
          {
            "file_id": "5c1ec6ad-812c-4bd5-be9c-fbac369d5a65",
            "page_content": "今天介绍一个自然现象。",
            "page_no": 1
          }
        ],
        "ppt_analysis_status": "SUCCEEDED"
      },
      "video_meta": {
        "audio_bit_rate": 0,
        "audio_channels": 0,
        "audio_codec": "string",
        "duration": 0,
        "error_info": {
          "error_code": "string",
          "error_msg": "string"
        },
        "frame_rate": "string",
        "height": 0,
        "mode": "Horizontal",
        "sample": 0,
        "video_bit_rate": 0,
        "video_codec": "string",
        "video_transcoding_status": "SUCCEEDED",
        "width": 0
      },
      "voice_model_meta": {
        "age": "MIDDLE",
        "external_voice_meta": {
          "provider": "XIMALAYA"
        },
        "is_enhance_rhythm": false,
        "is_flexus": true,
        "is_realtime_voice": true,
        "is_support_thai_auto_split": false,
        "is_support_vc_process": true,
        "language": "UNKNOW",
        "languages": [
          {}
        ],
        "model_type": "COMMON",
        "order": 1,
        "sex": "MALE",
        "speed_ratio": 0,
        "style": "string",
        "voice_capability": {
          "conversion_rate": 1,
          "conversion_rate_en": 1,
          "is_support_break_strength": true,
          "is_support_break_time": true,
          "is_support_phoneme": true,
          "is_support_phoneme_en": true,
          "is_support_prosody": true,
          "is_support_speed": true,
          "is_support_srt": true,
          "is_support_ssml_say_as": true,
          "is_support_ssml_sub": true,
          "is_support_voice_cache": true,
          "is_support_word": true
        },
        "volume_ratio": 0
      }
    },
    "asset_name": "yunsheng",
    "asset_order": 1,
    "asset_state": "ACTIVED",
    "asset_type": "HUMAN_MODEL_2D",
    "auto_operation_config": [
      {
        "operation": "BLOCK",
        "operation_time": "string"
      }
    ],
    "review_config": {
      "no_need_review": true
    },
    "shared_config": {
      "allowed_project_ids": [
        {}
      ],
      "expire_time": "string",
      "shared_type": "PRIVATE"
    },
    "supported_service": [
      {}
    ],
    "system_properties": [
      {
        "action": "ADD",
        "key": "STYLE_ID",
        "value": "UE"
      }
    ],
    "tags": [
      {}
    ]
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio UpdateDigitalAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    租户id
  asset_id
    string    资产ID。
  produce_id
    string    ai标识ID。
  asset_name
    string    资产名称。
  asset_description
    string    资产描述。
  app_user_id
    string    第三方用户ID。
    > * 即创建资产是通过X-App-UserId头域传入的值。
  create_time
    string    资产创建时间。
  update_time
    string    资产更新时间。
  asset_type
    string    资产类型。
    
    公共资产类型：
    * VOICE_MODEL：音色模型
    * VIDEO：视频文件
    * IMAGE：图片文件
    * PPT：幻灯片文件
    * MUSIC: 音乐
    * AUDIO: 音频
    * COMMON_FILE：通用文件
    
    分身数字人资产类型：
    * HUMAN_MODEL_2D：分身数字人模型
    * BUSINESS_CARD_TEMPLET: 数字人名片模板
  asset_state
    string    资产状态。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK: 资产被冻结，资产不可用，不可查看文件。
    * WAITING_DELETE：资产将被下线
  fail_type
    string    失败原因。
    * AUTOMATIC_REVIEW_REJECT：自动审核失败
    * MANUAL_REVIEW_REJECT：人工审核失败
  block_reason_code
    string    冻结原因编号。
  reason
    string    冻结/解冻/失败 原因。
  tags.[N]
    array<string>    标签列表。
    > 分身形象系统资产的tag定义如下：
    > - 行业：NEWS,BUSINESS,E-COMMERCE,MARKETING,KNOWLEDGE,EDUCATION,SPORTS
    > - 性别：MALE,FEMALE
    > - 姿势：FULL-BODY,HALF-BODY,STANDING,SITTING,WALKING
    > - 区域：ASIAN,WESTERN,MIDDLE-EASTERNER,AFRICAN,LATINO
  asset_extra_meta.voice_model_meta.order
    integer    **参数解释**：
    展示顺序。
    **约束限制**：
    不涉及。
  asset_extra_meta.voice_model_meta.model_type
    string    **参数解释**：
    声音资产类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * COMMON：通用情感模型
    * CLONE：语音克隆模型
  asset_extra_meta.voice_model_meta.sex
    string    **参数解释**：
    声音性别。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知性别声音
    * MALE：男性声音
    * FEMALE：女性声音
  asset_extra_meta.voice_model_meta.language
    string    **参数解释**：
    声音语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知
    * CN：中文
    * EN：英文
    * GER：德语
    * fr：法语
    * Kr：韩语
    * por：葡萄牙语
    * JPN：日语
    * Ita：意大利语
    * ESP：西班牙语
    * DBH：东北话
    * GT：港台
    * GXH：广西话
    * HBH：湖北话
    * SXH：陕西话
    * SCH：四川话
    * YY：粤语
    * Russian: 俄罗斯语
    * Filipino: 菲律宾语
    * Dutch: 荷兰语
    * Indonesian: 印尼语
    * Vietnamese: 越南语
    * Arabic: 阿拉伯语
    * Turkish: 土耳其语
    * Malay: 马来语
    * Thai: 泰语
    * Finnish: 芬兰语
  asset_extra_meta.voice_model_meta.languages.[N]
    array<string>    **参数解释**：
    声音语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知
    * CN：中文
    * EN：英文
    * GER：德语
    * fr：法语
    * Kr：韩语
    * por：葡萄牙语
    * JPN：日语
    * Ita：意大利语
    * ESP：西班牙语
    * DBH：东北话
    * GT：港台
    * GXH：广西话
    * HBH：湖北话
    * SXH：陕西话
    * SCH：四川话
    * YY：粤语
    * Russian: 俄罗斯语
    * Filipino: 菲律宾语
    * Dutch: 荷兰语
    * Indonesian: 印尼语
    * Vietnamese: 越南语
    * Arabic: 阿拉伯语
    * Turkish: 土耳其语
    * Malay: 马来语
    * Thai: 泰语
    * Finnish: 芬兰语
  asset_extra_meta.voice_model_meta.speed_ratio
    number    **参数解释**：
    语速缩放比例。
    **约束限制**：
    不涉及
  asset_extra_meta.voice_model_meta.volume_ratio
    number    **参数解释**：
    音量缩放比例。
    **约束限制**：
    不涉及
  asset_extra_meta.voice_model_meta.is_realtime_voice
    boolean    **参数解释**：
    该音色是否支持实时合成。
    **约束限制**：
    支持实时合成的音色，可以用于直播和智能交互场景。否则只能用于视频制作。
    **取值范围**：
    * true: 支持实时合成
    * false: 不支持实时合成
  asset_extra_meta.voice_model_meta.style
    string    风格参考
  asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme_en
    boolean    **参数解释**：
    该声音是否支持英文音标。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持英文音标
    * false: 不支持英文音标
  asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme
    boolean    **参数解释**：
    该声音是否支持中文多音字。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持中文多音字
    * false: 不支持中文多音字
  asset_extra_meta.voice_model_meta.voice_capability.is_support_break_time
    boolean    **参数解释**：
    该声音是否支持停顿。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持停顿
    * false: 不支持停顿
  asset_extra_meta.voice_model_meta.voice_capability.is_support_break_strength
    boolean    **参数解释**：
    该声音是否支持韵律。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持韵律
    * false: 不支持韵律
  asset_extra_meta.voice_model_meta.voice_capability.is_support_speed
    boolean    **参数解释**：
    该声音是否支持全局语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持全局语速
    * false: 不支持全局语速
  asset_extra_meta.voice_model_meta.voice_capability.is_support_prosody
    boolean    **参数解释**：
    该声音是否支持局部语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持局部语速
    * false: 不支持局部语速
  asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_say_as
    boolean    **参数解释**：
    该声音是否支持SSML的say-as标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的say-as标签
    * false: 不支持SSML的say-as标签
  asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_sub
    boolean    **参数解释**：
    该声音是否支持SSML的sub标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的sub标签
    * false: 不支持SSML的sub标签
  asset_extra_meta.voice_model_meta.voice_capability.is_support_word
    boolean    **参数解释**：
    该声音是否支持连读。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持连读
    * false: 不支持连读
  asset_extra_meta.voice_model_meta.voice_capability.is_support_voice_cache
    boolean    是否支持缓存。
  asset_extra_meta.voice_model_meta.voice_capability.conversion_rate
    number    **参数解释**：
    合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  asset_extra_meta.voice_model_meta.voice_capability.conversion_rate_en
    number    **参数解释**：
    英语的合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  asset_extra_meta.voice_model_meta.voice_capability.is_support_srt
    boolean    是否支持生成STR字幕文件。
  asset_extra_meta.voice_model_meta.external_voice_meta.provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：华为云EI TTS
    * MOBVOI：出门问问 TTS
    * AUDIOX：逻辑智能 TTS
    * SINOVOICE：捷通华声 TTS
    * DATABAKER：标贝 TTS
    * AISPEECH：思必驰 TTS
  asset_extra_meta.voice_model_meta.is_support_vc_process
    boolean    是否支持vc。
  asset_extra_meta.voice_model_meta.is_support_thai_auto_split
    boolean    是否支持泰语文本自动分句。
  asset_extra_meta.voice_model_meta.is_flexus
    boolean    是否是Flexus版本声音。
  asset_extra_meta.voice_model_meta.is_enhance_rhythm
    boolean    是否增强韵律
  asset_extra_meta.voice_model_meta.age
    string    音色年龄段：青年、中年、老年
  asset_extra_meta.ppt_meta.auto_analysis
    boolean    **参数解释**：
    PPT是否需要自动解析。
    **约束限制**：
    部分过于复杂的PPT或压缩比过高的PPT可能无法解析。
    超过50页PPT仅转换50页
    转换的图片无法保证完全还原，需要自行确认。
    **取值范围**：
    * true: 自动解析
    * false: 无需解析
  asset_extra_meta.ppt_meta.ppt_analysis_status
    string    **参数解释**：
    PPT解析状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * INITIALIZE：初始
    * WAITING：等待
    * CONVERTING：解析中
    * FAILED：失败
    * SUCCEEDED：成功
    * CANCELED：取消
    
    **默认取值**：
    不涉及
  asset_extra_meta.ppt_meta.error_info.error_code
    string    错误码。
  asset_extra_meta.ppt_meta.error_info.error_msg
    string    错误描述。
  asset_extra_meta.ppt_meta.page_count
    integer    **参数解释**：
    PPT页面总数。
    **约束限制**：
    不涉及
  asset_extra_meta.ppt_meta.pages.[N].page_no
    integer    **参数解释**：
    页面编号。
    **约束限制**：
    不涉及
  asset_extra_meta.ppt_meta.pages.[N].file_id
    string    **参数解释**：
    页面对应图片文件ID。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  asset_extra_meta.ppt_meta.pages.[N].page_content
    string    **参数解释**：
    页面对应图片文件ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-2048位
    **默认取值**：
    不涉及。
  asset_extra_meta.material_meta.components.[N].component_name
    string    素材组件名称。
  asset_extra_meta.material_meta.components.[N].component_type
    string    素材组件类型。
    * CLOTHES：衣服
    * PANTS：裤子
    * SHOES：鞋子
    * HAIR：头发
    * EYELASH：睫毛
    * EYEBROW：眉毛
  asset_extra_meta.material_meta.components.[N].component_desc
    string    素材组件描述。
  asset_extra_meta.human_model_2d_meta.is_action_editable
    boolean    **参数解释**：
    分身数字人的动作是否可编辑
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 动作可编辑
    * false: 动作不可编辑
  asset_extra_meta.human_model_2d_meta.is_live_copy
    boolean    **参数解释**：
    是否是直播间复刻任务
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 是直播间复刻任务
    * false: 不是直播间复刻任务
  asset_extra_meta.human_model_2d_meta.is_real_background
    boolean    **参数解释**：
    是否是实景分身数字人
    **约束限制**：
    实景分身数字人不做背景替换。
    **取值范围**：
    * true: 实景分身数字人
    * false: 普通分身数字人，不带背景。
  asset_extra_meta.human_model_2d_meta.support_live
    boolean    **参数解释**：
    是否支持直播
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持直播
    * false: 不支持直播。
  asset_extra_meta.human_model_2d_meta.model_version
    string    **参数解释**：
    分身数字人模型版本
    **约束限制**：
    不涉及
    **取值范围**：
    * V2: V2版本模型
    * V3：V3版本模型
    * V3_2：V3.2版本模型
    * V3_3：V3.3版本模型
  asset_extra_meta.human_model_2d_meta.model_resolution
    string    **参数解释**：
    分身数字人模型分辨率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  asset_extra_meta.human_model_2d_meta.device_names.[N]
    array<string>    **参数解释**：
    已执行编译任务设备类型列表。
    **约束限制**：
    支持走动的数字人，当前仅用于视频制作，不能用于直播和智能交互
    **取值范围**：
    设备名称列表最多16个。
    设备名称字符长度1-64位。
    **默认取值**：
    false
  asset_extra_meta.human_model_2d_meta.is_with_action_library
    boolean    分身数字人是否带原子动作库。
    > * 带原子动作库的分身数字人可做动作编排。
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_zh
    string    原子动作中文名称。
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_en
    string    原子动作英文名称。
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_duration
    number    动作时长
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].catalog
    string    动作分类名称。
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].file_name
    string    样例视频文件名，最大长度256，最小长度1。
  asset_extra_meta.human_model_2d_meta.action_tag_map.[N].tag
    string    动作标签。
  asset_extra_meta.human_model_2d_meta.is_flexus
    boolean    是否是Flexus版本分身数字人。
  asset_extra_meta.human_model_2d_meta.voice_asset_id
    string    形象关联的声音资产ID。
  asset_extra_meta.image_meta.codec
    string    **参数解释**：
    图片编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  asset_extra_meta.image_meta.width
    integer    **参数解释**：
    图片宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  asset_extra_meta.image_meta.height
    integer    **参数解释**：
    图片高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  asset_extra_meta.image_meta.size
    integer    **参数解释**：
    图片大小。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  asset_extra_meta.image_meta.mode
    string    **参数解释**：
    图片形态。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及。
  asset_extra_meta.image_meta.frame_rate
    string    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  asset_extra_meta.image_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.image_meta.error_info.error_code
    string    错误码。
  asset_extra_meta.image_meta.error_info.error_msg
    string    错误描述。
  asset_extra_meta.video_meta.video_codec
    string    **参数解释**：
    视频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.width
    integer    **参数解释**：
    视频画面宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.height
    integer    **参数解释**：
    视频画面高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.frame_rate
    string    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.video_bit_rate
    integer    **参数解释**：
    视频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.audio_codec
    string    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.audio_bit_rate
    integer    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.audio_channels
    integer    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.sample
    integer    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.mode
    string    **参数解释**：
    横向画面或纵向画面。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.video_transcoding_status
    string    **参数解释**：
    视频转码状态。
    **约束限制**：
    用户无需填写，系统自行填写。
    **取值范围**：
    * WAITING：等待
    * TRANSCODING：转码中
    * FAILED：失败
    * SUCCEEDED：成功
    
    **默认取值**：
    不涉及
  asset_extra_meta.video_meta.error_info.error_code
    string    错误码。
  asset_extra_meta.video_meta.error_info.error_msg
    string    错误描述。
  asset_extra_meta.audio_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.audio_meta.audio_codec
    string    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  asset_extra_meta.audio_meta.audio_bit_rate
    integer    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.audio_meta.audio_channels
    integer    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.audio_meta.sample
    integer    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  asset_extra_meta.audio_meta.error_info.error_code
    string    错误码。
  asset_extra_meta.audio_meta.error_info.error_msg
    string    错误描述。
  system_properties.[N].action
    string    **参数解释**：
    操作。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    * ADD：增加
    * DELETE：删除
    
    **默认取值**：
    不涉及
  system_properties.[N].key
    string    **参数解释**：
    系统属性条目。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    公共资产属性：
    * BACKGROUND_IMG：视频制作的背景图片。value设置成Yes
    * CREATED_BY_PLATFORM: 是否平台生成。
    * BACKGROUND_SCENE：视频制作的2D背景场景。value可选Horizontal（横屏）或者Vertical（竖屏）。
    * MEITUAN_MATERIAL_APPROVED: 美团平台已审核标识，value设置成YES。
    * IS_CONTROLLED: 是否管控。当前仅用于形象/声音资产。可取值YES。
    * LIVE_IS_AUTHORIZED：直播业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    * VIDEO_IS_AUTHORIZED：视频制作业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    * CHAT_IS_AUTHORIZED：智能交互业务是否已授权。当前仅用于形象/声音资产，业务授权。 可取值YES。
    
    分身数字人资产属性：
    * MATERIAL_IMG：素材图片，用作图片图层。value设置成Yes，否则控制台视频制作、直播等界面的贴图区域，将无法看到此图片。
    * MATERIAL_VIDEO：素材视频，用作视频图层。value设置成Yes，否则控制台视频制作、直播等界面的视频区域，将无法看到此视频。
    * DIGITAL_HUMAN_2D_VIDEO：分身数字人视频。
    * BUSINESS_CARD_VIDEO：名片视频。
    * BUSSINESS_CARD_VIDEO：名片视频(过期)
    * PHOTO_VIDEO：照片数字人视频。
    
    **默认取值**：
    不涉及
  system_properties.[N].value
    string    **参数解释**：
    系统属性属性值。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    字符长度1-1024位
    **默认取值**
    不涉及
  files.[N].file_id
    string    文件ID。
  files.[N].file_name
    string    文件名创建文件时候不区分大小写，最大长度256，最小长度1。
  files.[N].file_md5
    string    文件内容MD5值，固定24位。
  files.[N].file_size
    integer    文件总的大小，最小1，最大5368709120。
  files.[N].file_type
    string    文件类型（默认提取文件后缀）。
  files.[N].asset_file_category
    string    文件在资产中的分类。每种资产类型包含的文件分类不同。
    * MAIN：主文件
    * COVER：封面文件
    * PAGE：内容页图片
    * SAMPLE：样例音频
    * OTHER：其他文件
    * TEMPORARY：临时文件夹（用于文件替换时上传新文件）
    * PACKAGE：打包后的资产文件
    > * 资产类型为PPT时，包含MAIN、COVER、PAGE和OTHER
    > * 资产类型为VOICE_MODEL时，包含MAIN、SAMPLE(样例音频文件)和OTHER
    > * 资产类型为HUMAN_MODEL_2D时，包含MAIN、COVER、SAMPLE(动作样例)和OTHER(遮罩文件)
    > * 资产类型为BUSINESS_CARD_TEMPLET时，包含MAIN和COVER(名片效果图)
  files.[N].download_url
    string    文件下载URL，有效期为24小时。
  files.[N].state
    string    文件状态枚举:
    * CREATING：文件上传中
    * CREATED：文件已上传（自动审核通过）
    * FAILED：文件上传失败
    * CANCELLED：文件上传已取消
    * DELETING：文件删除中
    * DELETED：文件已删除
    * UPLOADED：文件已上传（尚未审核）
    * REVIEW：人工审核（文件已上传）
    * BLOCK：冻结
  files.[N].block_reason_code
    string    冻结原因编号。
  files.[N].reason
    string    审核失败原因
  files.[N].file_extra_meta.video_transcoding_status
    string    视频转码状态。
    * WAITING：等待
    * TRANSCODING：转码中
    * FAILED：失败
    * SUCCEEDED：成功
  asset_order
    integer    展示顺序
  supported_service.[N]
    array<string>    支持的业务类型。：
    * VIDEO_2D：分身数字人视频制作
    * LIVE_2D：分身数字人直播
    * CHAT_2D：分身数字人智能交互
  auto_operation_config.[N].operation
    string    BLOCK: 冻结
    DELETE：删除
  auto_operation_config.[N].operation_time
    string    资源过期时间，格式遵循：RFC 3339 如"2025-01-10T00:00:00Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_description": "男教师模型",
  "asset_id": "93769b5a-c8c6-4692-9c95-53933a1f0c93",
  "asset_name": "男教师",
  "asset_state": "ACTIVED",
  "asset_type": "HUMAN_MODEL_2D",
  "create_time": "2021-10-30T12:30:35Z",
  "files": [
    {
      "asset_file_category": "MAIN",
      "download_url": "https://{endpoint}:443/05a8ae5925000fb72f83c0091083231a/ca40212e1cdb64ab5f74446bcddb8eb9/model/image/24bad716-87b1-45e5-8912-6102f7693265.bin?AccessKeyId=F8DE4LGO7EOYY0CM9ERJ\u0026Expires=1657527524\u0026Signature=BWgSQpc4lMFFrtj2ae67fw679%2Bc%3D",
      "file_id": "24bad716-87b1-45e5-8912-6102f7693265",
      "file_md5": "38b8c2c1093dd0fec383a9d9ac940515",
      "file_name": "male001.bin",
      "file_size": 31032142,
      "file_type": "bin"
    },
    {
      "asset_file_category": "COVER",
      "download_url": "https://{endpoint}:443/05a8ae5925000fb72f83c0091083231a/ca40212e1cdb64ab5f74446bcddb8eb9/model/image/6dd0c018-7b8e-46aa-8a45-3075c161c500.png?AccessKeyId=F8DE4LGO7EOYY0CM9ERJ\u0026Expires=1657527524\u0026Signature=BWgSQpc4lMFFrtj2ae67fw679%2Bc%3D",
      "file_id": "6dd0c018-7b8e-46aa-8a45-3075c161c500",
      "file_md5": "38b8c2c1093dd0fec383a9d9ac940515",
      "file_name": "male001.png",
      "file_size": 110321,
      "file_type": "png"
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
