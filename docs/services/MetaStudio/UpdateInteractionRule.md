# UpdateInteractionRule

该接口用于互动规则库修改某条规则。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/smart-live-interaction-rule-groups/{{group_id}}/rules/{{rule_id}}`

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
  --group_id
    required    string    path    互动规则库ID。
  --rule_id
    required    string    path    互动规则ID。
  --event_type
    optional    integer    body    事件类型。 * 1：弹幕事件 * 2：用户入场事件 * 3：用户点赞事件 * 4：用户送礼事件 * 10: 预置话术事件
  --hit_condition.priority
    optional    integer    body    **参数解释**：
    优先级，数值越低优先级越高；取值0-999，默认值为500，为可选值
    **约束限制**：
    不涉及
  --hit_condition.relation
    optional    string    body    **参数解释**：
    条件关系。对于多个条件的逻辑运算关系。
    **约束限制**：
    不涉及。
    **取值范围**：
    * AND：表示多个条件同时满足。
    * OR：表示多个条件满足其一即可。
    * RESERVED：兜底回复不会去判断其他命中条件。
    
    **默认取值**：
    不涉及。
  --hit_condition.tags.[N].match
    optional    string    body    **参数解释**：
    匹配类型。关键词匹配建议使用REGEX。
    **约束限制**：
    不涉及。
    **取值范围**：
    * EQUAL: 完全相等
    * REGEX：正则匹配
    * MATH_GT：数值大于
    * MATH_GE：数值大于等于 
    * MATH_LT：数值小于
    * MATH_LE：数值小于等于
    * MATH_EQ：数值相等
    
    **默认取值**：
    不涉及
  --hit_condition.tags.[N].operation
    optional    string    body    **参数解释**：
    字段取值处理
    **约束限制**：
    不涉及
    **取值范围**：
    * SUM：累计
    * AVG：平均
    * COUNT：计数
    * NONE：无处理
  --hit_condition.tags.[N].tag
    optional    string    body    **参数解释**：
    事件内容关键字段
    > * event_type为1,2,3,4：与LiveEventReport中event.content中反序列化后的JSON字段对应。如：弹幕事件上报事件。
      {
        "timestamp": 1694481224245,
        "type": 1,
        "content": "{\"user\":{\"userId\":\"2027271526\",\"name\":\"***\",\"level\":17,\"badge\":\"\",\"badgeLevel\":0},\"content\":\"***\"}"
      }
      匹配弹幕内容，填写content；匹配用户平台等级，填写level。
    > * 10：固定填写content即可。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  --hit_condition.tags.[N].value
    optional    string    body    **参数解释**：
    匹配值。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-1024
    **默认取值**：
    不涉及。
  --rule_name
    optional    string    body    规则名称
  --trigger.extra_layer_config.asset_id
    optional    string    body    图层所需资产的资产id，外部资产信息无需填写
  --trigger.extra_layer_config.image_config.display_duration
    optional    integer    body    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.extra_layer_config.image_config.image_url
    optional    string    body    图片文件的URL。
  --trigger.extra_layer_config.layer_type
    optional    string    body    图层类型。
    - IMAGE： 素材图片图层
    - VIDEO： 素材视频图层
    - TEXT: 文本图层
  --trigger.extra_layer_config.position.dx
    optional    integer    body    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.extra_layer_config.position.dy
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.extra_layer_config.position.layer_index
    optional    integer    body    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  --trigger.extra_layer_config.size.height
    optional    integer    body    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  --trigger.extra_layer_config.size.width
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.extra_layer_config.text_config.display_duration
    optional    integer    body    **参数解释**：
    文本显示时长，单位s。
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致；若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.extra_layer_config.text_config.font_color
    optional    string    body    **参数解释**：
    字体颜色。RGB颜色值。
  --trigger.extra_layer_config.text_config.font_name
    optional    string    body    **参数解释**：
    字体。当前支持的字体：
    * HarmonyOS_Sans_SC_Black：鸿蒙粗体
    * HarmonyOS_Sans_SC_Regular：鸿蒙常规
    * HarmonyOS_Sans_SC_Thin：鸿蒙细体
    * fzyouh：方正瘦体
  --trigger.extra_layer_config.text_config.font_size
    optional    integer    body    **参数解释**：
    字体大小（像素）。
    
    业务取值范围：[4, 120]，请以业务取值范围为准。
  --trigger.extra_layer_config.text_config.text_context
    optional    string    body    文本。
  --trigger.extra_layer_config.text_config.text_type
    optional    string    body    **参数解释**：
    文本类型。
    * DYNAMIC：动态文本，需要进行关键字替换。
    * STATIC：静态文本。
  --trigger.extra_layer_config.video_config.display_duration
    optional    integer    body    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.extra_layer_config.video_config.video_cover_url
    optional    string    body    视频封面文件的URL。
  --trigger.extra_layer_config.video_config.video_url
    optional    string    body    视频文件的URL。
  --trigger.layer_config.asset_id
    optional    string    body    图层所需资产的资产id，外部资产信息无需填写
  --trigger.layer_config.image_config.display_duration
    optional    integer    body    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.layer_config.image_config.image_url
    optional    string    body    图片文件的URL。
  --trigger.layer_config.layer_type
    optional    string    body    图层类型。
    - IMAGE： 素材图片图层
    - VIDEO： 素材视频图层
    - TEXT: 文本图层
  --trigger.layer_config.position.dx
    optional    integer    body    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.layer_config.position.dy
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.layer_config.position.layer_index
    optional    integer    body    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  --trigger.layer_config.size.height
    optional    integer    body    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  --trigger.layer_config.size.width
    optional    integer    body    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  --trigger.layer_config.text_config.display_duration
    optional    integer    body    **参数解释**：
    文本显示时长，单位s。
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致；若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.layer_config.text_config.font_color
    optional    string    body    **参数解释**：
    字体颜色。RGB颜色值。
  --trigger.layer_config.text_config.font_name
    optional    string    body    **参数解释**：
    字体。当前支持的字体：
    * HarmonyOS_Sans_SC_Black：鸿蒙粗体
    * HarmonyOS_Sans_SC_Regular：鸿蒙常规
    * HarmonyOS_Sans_SC_Thin：鸿蒙细体
    * fzyouh：方正瘦体
  --trigger.layer_config.text_config.font_size
    optional    integer    body    **参数解释**：
    字体大小（像素）。
    
    业务取值范围：[4, 120]，请以业务取值范围为准。
  --trigger.layer_config.text_config.text_context
    optional    string    body    文本。
  --trigger.layer_config.text_config.text_type
    optional    string    body    **参数解释**：
    文本类型。
    * DYNAMIC：动态文本，需要进行关键字替换。
    * STATIC：静态文本。
  --trigger.layer_config.video_config.display_duration
    optional    integer    body    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  --trigger.layer_config.video_config.video_cover_url
    optional    string    body    视频封面文件的URL。
  --trigger.layer_config.video_config.video_url
    optional    string    body    视频文件的URL。
  --trigger.play_type
    optional    string    body    回复播放类型。
    - APPEND：追加，放置在场景播放队列尾部
    - INSERT： 插入，在两个音频文件，或者文本句末添加。
    - PLAY_NOW : 立即插入，收到指令后，立即播放，无需等待句末。
  --trigger.reply_audios.[N].audio_name
    optional    string    body    音频名
  --trigger.reply_audios.[N].audio_url
    optional    string    body    音频URL
  --trigger.reply_mode
    optional    string    body    **参数解释**：
    回复类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * SYSTEM_REPLY：系统自动回复预先设置的话术。
    * CALLBACK：回调给其他服务，携带设置的话术。
    * SYSTEM_REPLY_AND_CALLBACK：系统自动回复预先设置的话术，同时回调给用户,携带设置的话术。
    * SHOW_LAYER：仅显示叠加图层，不影响话术。
    * INTELLIGENT_REPLY：使用配置的大模型生成回复话术。
    
    **默认取值**：
    不涉及
  --trigger.reply_order
    optional    string    body    **参数解释**：
    回复话术选择次序。
    **约束限制**：
    不涉及
    **取值范围**：
    * RANDOM：随机
    * ORDER：顺序循环
    
    **默认取值**：
    不涉及
  --trigger.reply_role
    optional    string    body    **参数解释**：
    回复角色。
    **约束限制**：
    不涉及
    **取值范围**：
    * STREAMER：主播
    * CO_STREAMER：助播，仅声音。
  --trigger.reply_texts.[N]
    optional    array<string>    body    **参数解释**：
    回复话术集。
    **约束限制**：
    不涉及
    **取值范围**：
    最大支持5条预置话术。
    单条话术字符长度0-1024位。
    **默认取值**：
    不涉及
  --trigger.robot_id
    optional    string    body    **参数解释**：
    机器人ID。
    **约束限制**：
    reply_mode为INTELLIGENT_REPLY时必填，智能交互配置的大模型机器人ID。
    获取方法请参考[创建应用](CreateRobot.xml)。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及
  --trigger.time_window
    optional    integer    body    **参数解释**：
    处理抑制时长。单位秒。
    - -1：表示整场直播仅触发一次。
    - 0：表示无抑制，每次都触发。
    - 其他值n：表示n秒内仅触发一次。
    
    **约束限制**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio UpdateInteractionRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateInteractionRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    "rule_name": "string",
    "trigger": {
      "extra_layer_config": {
        "asset_id": "string",
        "image_config": {
          "display_duration": 0,
          "image_url": "string"
        },
        "layer_type": "IMAGE",
        "position": {
          "dx": 256,
          "dy": 512,
          "layer_index": 1
        },
        "size": {
          "height": 0,
          "width": 0
        },
        "text_config": {
          "display_duration": 0,
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "text_context": "string",
          "text_type": "DYNAMIC"
        },
        "video_config": {
          "display_duration": 0,
          "video_cover_url": "string",
          "video_url": "string"
        }
      },
      "layer_config": {
        "asset_id": "string",
        "image_config": {
          "display_duration": 0,
          "image_url": "string"
        },
        "layer_type": "IMAGE",
        "position": {
          "dx": 256,
          "dy": 512,
          "layer_index": 1
        },
        "size": {
          "height": 0,
          "width": 0
        },
        "text_config": {
          "display_duration": 0,
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "text_context": "string",
          "text_type": "DYNAMIC"
        },
        "video_config": {
          "display_duration": 0,
          "video_cover_url": "string",
          "video_url": "string"
        }
      },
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
        {}
      ],
      "robot_id": "e37a28485f684769aa537466e719629d",
      "time_window": 0
    }
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio UpdateInteractionRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_index
    string    **参数解释**：
    规则索引。用于触发规则时索引具体规则。
    **约束限制**：
    无需用户填写。
    **取值范围**：
    字符0-64位
    **默认取值**：
    不涉及。
  rule_name
    string    **参数解释**：
    规则名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符0-256位
    **默认取值**：
    不涉及。
  enabled
    boolean    **参数解释**：
    是否启用。
    **约束限制**：
    不涉及。
    **取值范围**：
    * true：启用
    * fasle：不启用
    
    **默认取值**：
    true
  event_type
    integer    **参数解释**：
    规则匹配直播事件类型。接口的取值范围[0,100]，实际业务取值如下所示：
    * 1：弹幕事件 
    * 2：用户入场事件 
    * 3：用户点赞事件
    * 4：用户送礼事件 
    * 10: 预置话术事件
    
    请以实际业务取值为准。
    > * 1,2,3,4：与LiveEventReport中的event.type对应。
    > * 10：匹配预置剧本
    
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及
  hit_condition.relation
    string    **参数解释**：
    条件关系。对于多个条件的逻辑运算关系。
    **约束限制**：
    不涉及。
    **取值范围**：
    * AND：表示多个条件同时满足。
    * OR：表示多个条件满足其一即可。
    * RESERVED：兜底回复不会去判断其他命中条件。
    
    **默认取值**：
    不涉及。
  hit_condition.priority
    integer    **参数解释**：
    优先级，数值越低优先级越高；取值0-999，默认值为500，为可选值
    **约束限制**：
    不涉及
  hit_condition.tags.[N].tag
    string    **参数解释**：
    事件内容关键字段
    > * event_type为1,2,3,4：与LiveEventReport中event.content中反序列化后的JSON字段对应。如：弹幕事件上报事件。
      {
        "timestamp": 1694481224245,
        "type": 1,
        "content": "{\"user\":{\"userId\":\"2027271526\",\"name\":\"***\",\"level\":17,\"badge\":\"\",\"badgeLevel\":0},\"content\":\"***\"}"
      }
      匹配弹幕内容，填写content；匹配用户平台等级，填写level。
    > * 10：固定填写content即可。
    
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  hit_condition.tags.[N].operation
    string    **参数解释**：
    字段取值处理
    **约束限制**：
    不涉及
    **取值范围**：
    * SUM：累计
    * AVG：平均
    * COUNT：计数
    * NONE：无处理
  hit_condition.tags.[N].match
    string    **参数解释**：
    匹配类型。关键词匹配建议使用REGEX。
    **约束限制**：
    不涉及。
    **取值范围**：
    * EQUAL: 完全相等
    * REGEX：正则匹配
    * MATH_GT：数值大于
    * MATH_GE：数值大于等于 
    * MATH_LT：数值小于
    * MATH_LE：数值小于等于
    * MATH_EQ：数值相等
    
    **默认取值**：
    不涉及
  hit_condition.tags.[N].value
    string    **参数解释**：
    匹配值。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-1024
    **默认取值**：
    不涉及。
  trigger.time_window
    integer    **参数解释**：
    处理抑制时长。单位秒。
    - -1：表示整场直播仅触发一次。
    - 0：表示无抑制，每次都触发。
    - 其他值n：表示n秒内仅触发一次。
    
    **约束限制**：
    不涉及
    **默认取值**：
    不涉及
  trigger.reply_mode
    string    **参数解释**：
    回复类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * SYSTEM_REPLY：系统自动回复预先设置的话术。
    * CALLBACK：回调给其他服务，携带设置的话术。
    * SYSTEM_REPLY_AND_CALLBACK：系统自动回复预先设置的话术，同时回调给用户,携带设置的话术。
    * SHOW_LAYER：仅显示叠加图层，不影响话术。
    * INTELLIGENT_REPLY：使用配置的大模型生成回复话术。
    
    **默认取值**：
    不涉及
  trigger.layer_config.layer_type
    string    图层类型。
    - IMAGE： 素材图片图层
    - VIDEO： 素材视频图层
    - TEXT: 文本图层
  trigger.layer_config.asset_id
    string    图层所需资产的资产id，外部资产信息无需填写
  trigger.layer_config.position.dx
    integer    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.layer_config.position.dy
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.layer_config.position.layer_index
    integer    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  trigger.layer_config.size.width
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.layer_config.size.height
    integer    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  trigger.layer_config.image_config.image_url
    string    图片文件的URL。
  trigger.layer_config.image_config.display_duration
    integer    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.layer_config.video_config.video_url
    string    视频文件的URL。
  trigger.layer_config.video_config.video_cover_url
    string    视频封面文件的URL。
  trigger.layer_config.video_config.display_duration
    integer    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.layer_config.text_config.text_type
    string    **参数解释**：
    文本类型。
    * DYNAMIC：动态文本，需要进行关键字替换。
    * STATIC：静态文本。
  trigger.layer_config.text_config.text_context
    string    文本。
  trigger.layer_config.text_config.font_name
    string    **参数解释**：
    字体。当前支持的字体：
    * HarmonyOS_Sans_SC_Black：鸿蒙粗体
    * HarmonyOS_Sans_SC_Regular：鸿蒙常规
    * HarmonyOS_Sans_SC_Thin：鸿蒙细体
    * fzyouh：方正瘦体
  trigger.layer_config.text_config.font_size
    integer    **参数解释**：
    字体大小（像素）。
    
    业务取值范围：[4, 120]，请以业务取值范围为准。
  trigger.layer_config.text_config.font_color
    string    **参数解释**：
    字体颜色。RGB颜色值。
  trigger.layer_config.text_config.display_duration
    integer    **参数解释**：
    文本显示时长，单位s。
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致；若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.extra_layer_config.layer_type
    string    图层类型。
    - IMAGE： 素材图片图层
    - VIDEO： 素材视频图层
    - TEXT: 文本图层
  trigger.extra_layer_config.asset_id
    string    图层所需资产的资产id，外部资产信息无需填写
  trigger.extra_layer_config.position.dx
    integer    **参数解释**：
    图层左上角像素点的X轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.extra_layer_config.position.dy
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值（画布左上角坐标是0x0）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.extra_layer_config.position.layer_index
    integer    **参数解释**：
    图片、视频、人物图的层顺序。
    > 图层顺序为从1开始的整数，底层图层顺序是1，往上依次增加。
    
    **约束限制**：
    如果出现重复则重复图层叠加关系随机。
  trigger.extra_layer_config.size.width
    integer    **参数解释**：
    图层图片左上角像素点的Y轴位置值图层图片宽度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。
  trigger.extra_layer_config.size.height
    integer    **参数解释**：
    图层图片高度像素值（相对画布大小）。
    横屏（16:9）画布像素为1920x1080；竖屏（9:16）画布像素为1080x1920。
    
    **约束限制**：
    该值为相对于画布的像素值，仅表示布局位置关系，与输出画面分辨率无关。|
  trigger.extra_layer_config.image_config.image_url
    string    图片文件的URL。
  trigger.extra_layer_config.image_config.display_duration
    integer    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.extra_layer_config.video_config.video_url
    string    视频文件的URL。
  trigger.extra_layer_config.video_config.video_cover_url
    string    视频封面文件的URL。
  trigger.extra_layer_config.video_config.display_duration
    integer    **参数解释**：
    图片显示时长，单位s。
    
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致。若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.extra_layer_config.text_config.text_type
    string    **参数解释**：
    文本类型。
    * DYNAMIC：动态文本，需要进行关键字替换。
    * STATIC：静态文本。
  trigger.extra_layer_config.text_config.text_context
    string    文本。
  trigger.extra_layer_config.text_config.font_name
    string    **参数解释**：
    字体。当前支持的字体：
    * HarmonyOS_Sans_SC_Black：鸿蒙粗体
    * HarmonyOS_Sans_SC_Regular：鸿蒙常规
    * HarmonyOS_Sans_SC_Thin：鸿蒙细体
    * fzyouh：方正瘦体
  trigger.extra_layer_config.text_config.font_size
    integer    **参数解释**：
    字体大小（像素）。
    
    业务取值范围：[4, 120]，请以业务取值范围为准。
  trigger.extra_layer_config.text_config.font_color
    string    **参数解释**：
    字体颜色。RGB颜色值。
  trigger.extra_layer_config.text_config.display_duration
    integer    **参数解释**：
    文本显示时长，单位s。
    显示时长规则为，若携带reply_texts、reply_audios，则与播放语音内容时长保持一致；若未携带，则与匹配的关键词语音内容时长保持一致。
  trigger.reply_texts.[N]
    array<string>    **参数解释**：
    回复话术集。
    **约束限制**：
    不涉及
    **取值范围**：
    最大支持5条预置话术。
    单条话术字符长度0-1024位。
    **默认取值**：
    不涉及
  trigger.reply_audios.[N].audio_url
    string    音频URL
  trigger.reply_audios.[N].audio_name
    string    音频名
  trigger.reply_order
    string    **参数解释**：
    回复话术选择次序。
    **约束限制**：
    不涉及
    **取值范围**：
    * RANDOM：随机
    * ORDER：顺序循环
    
    **默认取值**：
    不涉及
  trigger.reply_role
    string    **参数解释**：
    回复角色。
    **约束限制**：
    不涉及
    **取值范围**：
    * STREAMER：主播
    * CO_STREAMER：助播，仅声音。
  trigger.robot_id
    string    **参数解释**：
    机器人ID。
    **约束限制**：
    reply_mode为INTELLIGENT_REPLY时必填，智能交互配置的大模型机器人ID。
    获取方法请参考[创建应用](CreateRobot.xml)。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及
  trigger.play_type
    string    回复播放类型。
    - APPEND：追加，放置在场景播放队列尾部
    - INSERT： 插入，在两个音频文件，或者文本句末添加。
    - PLAY_NOW : 立即插入，收到指令后，立即播放，无需等待句末。
  review_config.no_need_review
    boolean    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  rule_id
    string    互动规则ID
  create_time
    string    创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  update_time
    string    更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_id": "26f06524-4f75-4b3a-a853-b649a21aaf66"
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
