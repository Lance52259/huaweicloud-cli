# ListAssets

该接口用于查询资产库中的媒体资产列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-assets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --accurate_query_field
    optional    array<string>    query    使用精确查询的字段
  --action_editable
    optional    boolean    query    动作是否可编辑。仅在分身数字人模型查询时有效。
  --app_user_id
    optional    string    query    第三方用户ID。不允许输入中文。
  --asset_id
    optional    array<string>    query    资产id
  --asset_source
    optional    string    query    资产来源。
    * SYSTEM：系统资产
    * CUSTOMIZATION：租户资产
    * ALL：所有资产
    
    默认查询租户资产。
  --asset_state
    optional    string    query    资产状态。多个资产状态使用英文逗号分隔。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK：资产被冻结，资产不可用，不可查看文件。
    * WAITING_DELETE：资产将被下线
    默认查询所有状态的资产。
  --asset_type
    optional    string    query    资产类型。多个类型使用英文逗号分隔。
    * VOICE_MODEL：音色模型（仅系统管理员可上传）
    * VIDEO：视频文件
    * IMAGE：图片文件
    * PPT：幻灯片文件
    * MATERIAL：风格化素材
    * HUMAN_MODEL_2D: 2D数字人网络模型
    * BUSINESS_CARD_TEMPLET: 数字人名片模板
    * MUSIC: 音乐
    * AUDIO: 音频
  --end_time
    optional    string    query    结束时间。格式遵循：RFC 3339 如"2021-01-10T10:43:17Z"。
  --exclude_device_name
    optional    string    query    资产已执行的任务名称
  --human_model_2d_version
    optional    string    query    模型版本
  --include_device_name
    optional    string    query    资产已执行的任务名称
  --is_movable
    optional    boolean    query    分身数字人是否支持走动。仅在分身数字人模型查询时有效。
  --is_realtime_voice
    optional    boolean    query    音色是否支持实时合成。仅在音色查询时有效。
    > * 支持实时合成的音色，可以用于直播和智能交互场景。否则只能用于视频制作。
  --is_with_action_library
    optional    boolean    query    分身数字人是否带原子动作库。
    > * 带原子动作库的分身数字人可做动作编排。
  --language
    optional    string    query    语言。多选使用英文逗号分隔。
  --limit
    optional    integer    query    每页显示的条目数量。
  --name
    optional    string    query    按名称模糊查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --role
    optional    string    query    角色。 SHARER：共享方，SHAREE：被共享方
  --sex
    optional    string    query    性别。多选使用英文逗号分隔。
  --sort_dir
    optional    string    query    排序方式。
    * asc：升序
    * desc：降序
    
    默认asc升序。
  --sort_key
    optional    string    query    排序字段，支持的排序方式有：
    - 按创建时间排序：create_time
    - 按更新时间排序：update_time
    - 按资产排序：asset_order
  --start_time
    optional    string    query    起始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  --style_id
    optional    string    query    基于风格化ID查询关联资产。
    * system_male_001：男性风格01
    * system_female_001：女性风格01
    * system_male_002：男性风格02 
    * system_female_002：女性风格02
  --supported_service
    optional    string    query    资产支持的业务类型。默认查询所有资产。
    * VIDEO_2D：分身数字人视频制作
    * LIVE_2D：分身数字人直播
    * CHAT_2D：分身数字人智能交互
  --system_property
    optional    string    query    系统属性。
    
    key和value间用":"分隔，多个key之间用","分隔。
    
    如system_property=BACKGROUND_IMG:Yes,RENDER_ENGINE:MetaEngine。
    
    不同Key对应Value取值如下：
    
    公共资产属性：
    * BACKGROUND_IMG：视频制作的2D背景图片，可取值Yes
    * CREATED_BY_PLATFORM：是否平台生成，可取值Yes
    
    分身数字人资产属性：
    * MATERIAL_IMG：素材图片，用作前景。可取值Yes
    * MATERIAL_VIDEO：素材视频，用作前景。可取值Yes
    
    数字人资产属性：
    * BACKGROUND_SCENE：视频制作的2D背景场景，可取值Horizontal（横屏）或者Vertical（竖屏）
  --tag
    optional    string    query    按标签模糊查询。
  --tag_combination_type
    optional    string    query    标签查询组合方式
    INTERSECTION：交集
    UNION_SET：并集
  --voice_provider
    optional    string    query    取值：HUAWEI_METASTUDIO、MOBVOI。
    HUAWEI_METASTUDIO：MetaStudio自研音色
    MOBVOI：出门问问音色
```

## 请求示例

1. 执行 `hcloud MetaStudio ListAssets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListAssets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "accurate_query_field": [
      "value1"
    ],
    "action_editable": true,
    "app_user_id": "value",
    "asset_id": [
      "value1"
    ],
    "asset_source": "value",
    "asset_state": "value",
    "asset_type": "value",
    "end_time": "value",
    "exclude_device_name": "value",
    "human_model_2d_version": "value",
    "include_device_name": "value",
    "is_movable": true,
    "is_realtime_voice": true,
    "is_with_action_library": true,
    "language": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "role": "value",
    "sex": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "style_id": "value",
    "supported_service": "value",
    "system_property": "value",
    "tag": "value",
    "tag_combination_type": "value",
    "voice_provider": "value"
  }
}
```

```bash
hcloud MetaStudio ListAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    资产总数。
  assets.[N].project_id
    string    租户id
  assets.[N].asset_id
    string    资产ID。
  assets.[N].produce_id
    string    ai标识ID。
  assets.[N].asset_name
    string    资产名称。
  assets.[N].asset_description
    string    资产描述。
  assets.[N].app_user_id
    string    第三方用户ID。
    > * 即创建资产是通过X-App-UserId头域传入的值。
  assets.[N].create_time
    string    资产创建时间。
  assets.[N].update_time
    string    资产更新时间。
  assets.[N].asset_type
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
  assets.[N].asset_state
    string    资产状态。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK: 资产被冻结，资产不可用，不可查看文件。
    * WAITING_DELETE：资产将被下线
  assets.[N].fail_type
    string    失败原因。
    * AUTOMATIC_REVIEW_REJECT：自动审核失败
    * MANUAL_REVIEW_REJECT：人工审核失败
  assets.[N].block_reason_code
    string    冻结原因编号。
  assets.[N].reason
    string    冻结/解冻/失败 原因。
  assets.[N].tags.[N]
    array<string>    标签列表。
    > 分身形象系统资产的tag定义如下：
    > - 行业：NEWS,BUSINESS,E-COMMERCE,MARKETING,KNOWLEDGE,EDUCATION,SPORTS
    > - 性别：MALE,FEMALE
    > - 姿势：FULL-BODY,HALF-BODY,STANDING,SITTING,WALKING
    > - 区域：ASIAN,WESTERN,MIDDLE-EASTERNER,AFRICAN,LATINO
  assets.[N].asset_extra_meta.voice_model_meta.order
    integer    **参数解释**：
    展示顺序。
    **约束限制**：
    不涉及。
  assets.[N].asset_extra_meta.voice_model_meta.model_type
    string    **参数解释**：
    声音资产类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * COMMON：通用情感模型
    * CLONE：语音克隆模型
  assets.[N].asset_extra_meta.voice_model_meta.sex
    string    **参数解释**：
    声音性别。
    **约束限制**：
    不涉及。
    **取值范围**：
    * UNKNOW：未知性别声音
    * MALE：男性声音
    * FEMALE：女性声音
  assets.[N].asset_extra_meta.voice_model_meta.language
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
  assets.[N].asset_extra_meta.voice_model_meta.languages.[N]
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
  assets.[N].asset_extra_meta.voice_model_meta.speed_ratio
    number    **参数解释**：
    语速缩放比例。
    **约束限制**：
    不涉及
  assets.[N].asset_extra_meta.voice_model_meta.volume_ratio
    number    **参数解释**：
    音量缩放比例。
    **约束限制**：
    不涉及
  assets.[N].asset_extra_meta.voice_model_meta.is_realtime_voice
    boolean    **参数解释**：
    该音色是否支持实时合成。
    **约束限制**：
    支持实时合成的音色，可以用于直播和智能交互场景。否则只能用于视频制作。
    **取值范围**：
    * true: 支持实时合成
    * false: 不支持实时合成
  assets.[N].asset_extra_meta.voice_model_meta.style
    string    风格参考
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme_en
    boolean    **参数解释**：
    该声音是否支持英文音标。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持英文音标
    * false: 不支持英文音标
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_phoneme
    boolean    **参数解释**：
    该声音是否支持中文多音字。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持中文多音字
    * false: 不支持中文多音字
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_break_time
    boolean    **参数解释**：
    该声音是否支持停顿。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持停顿
    * false: 不支持停顿
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_break_strength
    boolean    **参数解释**：
    该声音是否支持韵律。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持韵律
    * false: 不支持韵律
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_speed
    boolean    **参数解释**：
    该声音是否支持全局语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持全局语速
    * false: 不支持全局语速
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_prosody
    boolean    **参数解释**：
    该声音是否支持局部语速。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持局部语速
    * false: 不支持局部语速
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_say_as
    boolean    **参数解释**：
    该声音是否支持SSML的say-as标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的say-as标签
    * false: 不支持SSML的say-as标签
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_ssml_sub
    boolean    **参数解释**：
    该声音是否支持SSML的sub标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持SSML的sub标签
    * false: 不支持SSML的sub标签
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_word
    boolean    **参数解释**：
    该声音是否支持连读。
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持连读
    * false: 不支持连读
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_voice_cache
    boolean    是否支持缓存。
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.conversion_rate
    number    **参数解释**：
    合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.conversion_rate_en
    number    **参数解释**：
    英语的合成率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 0-50
  assets.[N].asset_extra_meta.voice_model_meta.voice_capability.is_support_srt
    boolean    是否支持生成STR字幕文件。
  assets.[N].asset_extra_meta.voice_model_meta.external_voice_meta.provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：华为云EI TTS
    * MOBVOI：出门问问 TTS
    * AUDIOX：逻辑智能 TTS
    * SINOVOICE：捷通华声 TTS
    * DATABAKER：标贝 TTS
    * AISPEECH：思必驰 TTS
  assets.[N].asset_extra_meta.voice_model_meta.is_support_vc_process
    boolean    是否支持vc。
  assets.[N].asset_extra_meta.voice_model_meta.is_support_thai_auto_split
    boolean    是否支持泰语文本自动分句。
  assets.[N].asset_extra_meta.voice_model_meta.is_flexus
    boolean    是否是Flexus版本声音。
  assets.[N].asset_extra_meta.voice_model_meta.is_enhance_rhythm
    boolean    是否增强韵律
  assets.[N].asset_extra_meta.voice_model_meta.age
    string    音色年龄段：青年、中年、老年
  assets.[N].asset_extra_meta.ppt_meta.auto_analysis
    boolean    **参数解释**：
    PPT是否需要自动解析。
    **约束限制**：
    部分过于复杂的PPT或压缩比过高的PPT可能无法解析。
    超过50页PPT仅转换50页
    转换的图片无法保证完全还原，需要自行确认。
    **取值范围**：
    * true: 自动解析
    * false: 无需解析
  assets.[N].asset_extra_meta.ppt_meta.ppt_analysis_status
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
  assets.[N].asset_extra_meta.ppt_meta.error_info.error_code
    string    错误码。
  assets.[N].asset_extra_meta.ppt_meta.error_info.error_msg
    string    错误描述。
  assets.[N].asset_extra_meta.ppt_meta.page_count
    integer    **参数解释**：
    PPT页面总数。
    **约束限制**：
    不涉及
  assets.[N].asset_extra_meta.ppt_meta.pages.[N].page_no
    integer    **参数解释**：
    页面编号。
    **约束限制**：
    不涉及
  assets.[N].asset_extra_meta.ppt_meta.pages.[N].file_id
    string    **参数解释**：
    页面对应图片文件ID。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.ppt_meta.pages.[N].page_content
    string    **参数解释**：
    页面对应图片文件ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-2048位
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.material_meta.components.[N].component_name
    string    素材组件名称。
  assets.[N].asset_extra_meta.material_meta.components.[N].component_type
    string    素材组件类型。
    * CLOTHES：衣服
    * PANTS：裤子
    * SHOES：鞋子
    * HAIR：头发
    * EYELASH：睫毛
    * EYEBROW：眉毛
  assets.[N].asset_extra_meta.material_meta.components.[N].component_desc
    string    素材组件描述。
  assets.[N].asset_extra_meta.human_model_2d_meta.is_action_editable
    boolean    **参数解释**：
    分身数字人的动作是否可编辑
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 动作可编辑
    * false: 动作不可编辑
  assets.[N].asset_extra_meta.human_model_2d_meta.is_live_copy
    boolean    **参数解释**：
    是否是直播间复刻任务
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 是直播间复刻任务
    * false: 不是直播间复刻任务
  assets.[N].asset_extra_meta.human_model_2d_meta.is_real_background
    boolean    **参数解释**：
    是否是实景分身数字人
    **约束限制**：
    实景分身数字人不做背景替换。
    **取值范围**：
    * true: 实景分身数字人
    * false: 普通分身数字人，不带背景。
  assets.[N].asset_extra_meta.human_model_2d_meta.support_live
    boolean    **参数解释**：
    是否支持直播
    **约束限制**：
    不涉及
    **取值范围**：
    * true: 支持直播
    * false: 不支持直播。
  assets.[N].asset_extra_meta.human_model_2d_meta.model_version
    string    **参数解释**：
    分身数字人模型版本
    **约束限制**：
    不涉及
    **取值范围**：
    * V2: V2版本模型
    * V3：V3版本模型
    * V3_2：V3.2版本模型
    * V3_3：V3.3版本模型
  assets.[N].asset_extra_meta.human_model_2d_meta.model_resolution
    string    **参数解释**：
    分身数字人模型分辨率。
    **约束限制**：
    不涉及
    **取值范围**：
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  assets.[N].asset_extra_meta.human_model_2d_meta.device_names.[N]
    array<string>    **参数解释**：
    已执行编译任务设备类型列表。
    **约束限制**：
    支持走动的数字人，当前仅用于视频制作，不能用于直播和智能交互
    **取值范围**：
    设备名称列表最多16个。
    设备名称字符长度1-64位。
    **默认取值**：
    false
  assets.[N].asset_extra_meta.human_model_2d_meta.is_with_action_library
    boolean    分身数字人是否带原子动作库。
    > * 带原子动作库的分身数字人可做动作编排。
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_zh
    string    原子动作中文名称。
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_name_en
    string    原子动作英文名称。
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].action_duration
    number    动作时长
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].catalog
    string    动作分类名称。
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].file_name
    string    样例视频文件名，最大长度256，最小长度1。
  assets.[N].asset_extra_meta.human_model_2d_meta.action_tag_map.[N].tag
    string    动作标签。
  assets.[N].asset_extra_meta.human_model_2d_meta.is_flexus
    boolean    是否是Flexus版本分身数字人。
  assets.[N].asset_extra_meta.human_model_2d_meta.voice_asset_id
    string    形象关联的声音资产ID。
  assets.[N].asset_extra_meta.image_meta.codec
    string    **参数解释**：
    图片编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.image_meta.width
    integer    **参数解释**：
    图片宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.image_meta.height
    integer    **参数解释**：
    图片高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.image_meta.size
    integer    **参数解释**：
    图片大小。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.image_meta.mode
    string    **参数解释**：
    图片形态。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及。
  assets.[N].asset_extra_meta.image_meta.frame_rate
    string    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.image_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.image_meta.error_info.error_code
    string    错误码。
  assets.[N].asset_extra_meta.image_meta.error_info.error_msg
    string    错误描述。
  assets.[N].asset_extra_meta.video_meta.video_codec
    string    **参数解释**：
    视频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.width
    integer    **参数解释**：
    视频画面宽度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.height
    integer    **参数解释**：
    视频画面高度。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.frame_rate
    string    **参数解释**：
    视频帧率。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.video_bit_rate
    integer    **参数解释**：
    视频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.audio_codec
    string    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.audio_bit_rate
    integer    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.audio_channels
    integer    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.sample
    integer    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.mode
    string    **参数解释**：
    横向画面或纵向画面。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    * Horizontal：横向
    * Vertical：纵向
    
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.video_meta.video_transcoding_status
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
  assets.[N].asset_extra_meta.video_meta.error_info.error_code
    string    错误码。
  assets.[N].asset_extra_meta.video_meta.error_info.error_msg
    string    错误描述。
  assets.[N].asset_extra_meta.audio_meta.duration
    integer    **参数解释**：
    时长,单位秒。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.audio_meta.audio_codec
    string    **参数解释**：
    音频编码格式。
    **约束限制**：
    用户无需填写，系统自行提取。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.audio_meta.audio_bit_rate
    integer    **参数解释**：
    音频平均码率,单位kbps。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.audio_meta.audio_channels
    integer    **参数解释**：
    音频声道数。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.audio_meta.sample
    integer    **参数解释**：
    采样率,HZ。
    **约束限制**：
    用户无需填写，系统自行提取。
    **默认取值**：
    不涉及
  assets.[N].asset_extra_meta.audio_meta.error_info.error_code
    string    错误码。
  assets.[N].asset_extra_meta.audio_meta.error_info.error_msg
    string    错误描述。
  assets.[N].system_properties.[N].action
    string    **参数解释**：
    操作。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    * ADD：增加
    * DELETE：删除
    
    **默认取值**：
    不涉及
  assets.[N].system_properties.[N].key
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
  assets.[N].system_properties.[N].value
    string    **参数解释**：
    系统属性属性值。
    **约束限制**：
    系统属性仅为系统设置，普通用户无法修改。
    **取值范围**：
    字符长度1-1024位
    **默认取值**
    不涉及
  assets.[N].files.[N].file_id
    string    文件ID。
  assets.[N].files.[N].file_name
    string    文件名创建文件时候不区分大小写，最大长度256，最小长度1。
  assets.[N].files.[N].file_md5
    string    文件内容MD5值，固定24位。
  assets.[N].files.[N].file_size
    integer    文件总的大小，最小1，最大5368709120。
  assets.[N].files.[N].file_type
    string    文件类型（默认提取文件后缀）。
  assets.[N].files.[N].asset_file_category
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
  assets.[N].files.[N].download_url
    string    文件下载URL，有效期为24小时。
  assets.[N].files.[N].state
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
  assets.[N].files.[N].block_reason_code
    string    冻结原因编号。
  assets.[N].files.[N].reason
    string    审核失败原因
  assets.[N].files.[N].file_extra_meta.video_transcoding_status
    string    视频转码状态。
    * WAITING：等待
    * TRANSCODING：转码中
    * FAILED：失败
    * SUCCEEDED：成功
  assets.[N].asset_order
    integer    展示顺序
  assets.[N].supported_service.[N]
    array<string>    支持的业务类型。：
    * VIDEO_2D：分身数字人视频制作
    * LIVE_2D：分身数字人直播
    * CHAT_2D：分身数字人智能交互
  assets.[N].auto_operation_config.[N].operation
    string    BLOCK: 冻结
    DELETE：删除
  assets.[N].auto_operation_config.[N].operation_time
    string    资源过期时间，格式遵循：RFC 3339 如"2025-01-10T00:00:00Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [
    {
      "asset_description": "背景图片",
      "asset_id": "24bad716-87b1-45e5-8912-6102f7693265",
      "asset_name": "文旅3",
      "asset_state": "ACTIVED",
      "asset_type": "IMAGE",
      "create_time": "2021-10-30T12:30:35Z",
      "files": [
        {
          "asset_file_category": "MAIN",
          "download_url": "https://metastudio.obs.cn-north-4.myhuaweicloud.com:443/SYSTEM/d6e7dde03cab4ce06f2c3cbb19f2682c/9fd37af847980ae086c98d282570bd72.png?AWSAccessKeyId=MYEO6O12LEA6YE2TYTW8\u0026Expires=1706739167\u0026response-content-disposition=attachment%3B+filename*%3Dutf-8%27%27%25E6%2596%2587%25E6%2597%2585%25E9%25A3%258E3.png\u0026x-amz-security-token=ggpjbi1ub3JQ4IEfiM6O\u0026Signature=NzXKRDLDNmkWQI4axyMrTMtKS8k%3D",
          "file_id": "93769b5a-c8c6-4692-9c95-53933a1f0c93",
          "file_md5": "6sxnj34jQZFvuJhXRwD7nw==",
          "file_name": "文旅风3.png",
          "file_size": 6519699,
          "file_type": "png",
          "state": "CREATED"
        }
      ],
      "tags": [
        "文旅"
      ]
    }
  ],
  "count": 1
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
