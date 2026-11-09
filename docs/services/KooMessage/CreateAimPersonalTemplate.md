# CreateAimPersonalTemplate

用于用户创建个人模板。

> 请求中所有字符串不允许携带“<”、“>”、“\&amp;amp;”或多个空格。
> 模板内容需加“拒收请回复R”。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --card_id
    required    string    body    布局类型。
    - MultipleImageAndText：多图文类
    - StandardImageAndText：图文类
    - PureText：长文本类
    - VideoImageAndText：视频图文类
    - Video：视频类
    - ECImageAndText：电商类
    - RedPacket：红包类
    - RedPacketPersonal：个性化红包类
    - ImageTextAndVideo：图文视频类
    - Notification1：一般通知类
    - Notification2：增强通知类
    - Carousel：横滑类1
    - CarouselTitle：横滑类2
    - CarouselSquareImage：图片轮播类（1:1）
    - CarouselImageSixteenToNine：图片轮播类（16:9）
    - CarouselVerticalImage：图片轮播类（48:65）
    - CardVoucher：单卡券
    - CardVouchers：多卡券（最多支持四张卡券）
    - Ecommerce：电商多商品类
    - Trip1：机票类
    - Trip2：火车票类
    - Trip3：汽车票类
    - PlaneTrip：增强机票类
    - SimplePoster：海报类
    - NativePureText：超文本普通类
    - NativeImageAndText：超文本增强类
    - ShortVideo：短剧视频类
    - ShortVideoImage：短剧图片类
    - EcommerceCouponVertical：电商领券类竖版
    
    > 当送审厂商包含vivo时，各布局类型上传的图片最小像素要求如下：
    > - card_id为StandardImageAndText，宽高比为16:9时，图片的最小像素为1088px*612px。
    > - card_id为MultipleImageAndText，宽高比为16:9时，图片的最小像素为1088px*612px。
    > - card_id为MultipleImageAndText，宽高比为1:1时，图片的最小像素为320px*320px。
    > - card_id为Video，宽高比为16:9时，视频封面图片的最小像素为1088px*612px。
    > - card_id为RedPacket，宽高比为1:1时，图片的最小像素为320px*320px。
    > - card_id为CarouselImageSixteenToNine，宽高比为16:9时，图片的最小像素为1088px*612px。
    > - card_id为CarouselSquareImage，宽高比为1:1时，图片的最小像素为1088px*1088px。
    > - card_id为CarouselVerticalImage，宽高比为48:65时，图片的最小像素为960px*1300px。
    > - card_id为Notification1，宽高比为3:1时，图片的最小像素为576px*192px。
    > - card_id为Notification2，宽高比为3:1时，图片的最小像素为576px*192px。
    > - card_id为ECImageAndText，宽高比为1:1时，图片的最小像素为1088px*1088px。
  --pages.[N].contents.[N].position_number
    required    integer    body    卡片组件的位置序号。
    > 资源在卡片上相对的位置序号，按照优先从左到右，再从上到下的编排原则，统一编号。
  --pages.[N].contents.[N].type
    required    string    body    模板资源类型。
    - text：表示文本
    - image：表示图片
    - video：表示视频
    - button：表示按钮
    - followPub：表示华为服务号，暂不支持
    
    > 图片轮播类模板最多可以放5张图片，即card_id为CarouselSquareImage、CarouselImageSixteenToNine、CarouselVerticalImage时，type为image的资源最多有5个。
  --pages.[N].page_order
    required    integer    body    分页显示，指示当前展示第几页，从1开始，最大支持10页。
  --tpl_name
    required    string    body    智能信息模板名称。
  --use_id
    required    integer    body    模板用途。
    
    - 1：表示商用
    - 2：表示试商用
    
    
    > - 模板用途为1，即“商用”时，所有字段中不允许有测试字样，否则影响送审
    > - 模板用途为2，即“试商用”时，请在模板名称（tpl_name）、模板主标题中增加测试字样
  --factorys.[N].factory_type
    optional    string    body    厂商类型。
    
    - HUAWEI：华为
    - XIAOMI：小米
    - OPPO：OPPO
    - VIVO：VIVO
    - MEIZU：魅族
    - SAMSUNG：三星
    
    > 各厂商支持的布局类型，布局类型与card_id字段相对应。分别如下：
    > - HUAWEI：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、长文本类（PureText）、横滑类1（Carousel）、横滑类2（CarouselTitle）、视频图文类（VideoImageAndText）、视频类（Video）、电商类（ECImageAndText）、红包类（RedPacket）、个性化红包类（RedPacketPersonal）、增强通知类（Notification2）、图片轮播类1:1（CarouselSquareImage）、图片轮播类16:9（CarouselImageSixteenToNine）、图片轮播类48:65（CarouselVerticalImage）、图文视频类（ImageTextAndVideo）、一般通知类（Notification1）、单卡券（CardVoucher）、多卡券（CardVouchers）、电商多商品类（Ecommerce）、电商领券类竖版（EcommerceCouponVertical）、机票类（Trip1）、火车票类（Trip2）、汽车票类（Trip3）、增强机票类（PlaneTrip）、海报类（SimplePoster）、超文本普通类（NativePureText）、超文本增强类（NativeImageAndText）、短剧视频类（ShortVideo）
    > - XIAOMI：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、红包类（RedPacket）、增强通知类（Notification2）、一般通知类（Notification1）
    > - OPPO：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、长文本类（PureText）、横滑类（Carousel）、视频类（Video）、电商类（ECImageAndText）、红包类（RedPacket）、图片轮播类1:1（CarouselSquareImage）、图片轮播类16:9（CarouselImageSixteenToNine）、图片轮播类48:65（CarouselVerticalImage）、单卡券（CardVoucher）
    > - MEIZU：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、横滑类1（Carousel）、横滑类2（CarouselTitle）
    > - VIVO：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、图片轮播类1:1（CarouselSquareImage）、图片轮播类16:9（CarouselImageSixteenToNine）、图片轮播类48:65（CarouselVerticalImage）、视频类（Video）、电商类（ECImageAndText）、红包类（RedPacket）、增强通知类（Notification2）、一般通知类（Notification1）、个性化红包类（RedPacketPersonal）、单卡券（CardVoucher）
    > - 三星：多图文类（MultipleImageAndText）、图文类（StandardImageAndText）、长文本类（PureText）、横滑类1（Carousel）、横滑类2（CarouselTitle）、视频图文类（VideoImageAndText）、视频类（Video）、电商类（ECImageAndText）、红包类（RedPacket）、图片轮播类1:1（CarouselSquareImage）、图片轮播类16:9（CarouselImageSixteenToNine）、图片轮播类48:65（CarouselVerticalImage）、图文视频类（ImageTextAndVideo）、一般通知类（Notification1）、机票类（Trip1）、火车票类（Trip2）、汽车票类（Trip3）
  --factorys.[N].state
    optional    integer    body    支持状态。
    - 1：支持
    - 0：不支持
  --pages.[N].contents.[N].action.address
    optional    string    body    地址的详细说明。
    
    > action_type=OPEN_MAP为必填。不能超过100个字符。示例：高新中四道龙泰利科技大厦。
  --pages.[N].contents.[N].action.begin_time
    optional    string    body    日程开始时间。格式为：yyyy-MM-dd HH:mm:ss。
    
    > 当action_type=OPEN_SCHEDULE时为必填。
  --pages.[N].contents.[N].action.body
    optional    string    body    邮件正文/短信正文。
    
    > action_type=OPEN_SMS或OPEN_EMAIL为必填。不能超过100个字符。
    >
    > 短信正文示例1：今天回家吃饭吗；
    >
    > 邮件正文示例2：您有一张优惠券领取。
  --pages.[N].contents.[N].action.content
    optional    string    body    弹窗内容。
    
    > action_type=OPEN_POPUP为必填。不能超过100个字符。示例：是否喜欢该商品。
  --pages.[N].contents.[N].action.description
    optional    string    body    日程内容描述。
    
    > action_type=OPEN_SCHEDULE为必填。不能超过100个字符。示例：评审这个月版本需求。
  --pages.[N].contents.[N].action.end_time
    optional    string    body    日程结束时间。格式为：yyyy-MM-dd HH:mm:ss。
    
    > 当action_type=OPEN_SCHEDULE时为必填。
  --pages.[N].contents.[N].action.floor_type
    optional    integer    body    兜底类型。如果传入的厂商不支持该兜底类型，接口会返回错误。如果不传入厂商，则不对兜底类型进行校。
    - 0：打开应用市场
    - 1：打开H5页面（通过收件箱内置浏览器打开）
    - 2：打开浏览器
    - 3：打开快应用
    
    > action_type=OPEN_APP为选填，其他类型不填；action_type=OPEN_APP时此参数不填则默认打开应用市场。打开链接为http格式时必须选择打开浏览器；打开链接为https格式且内容只是一个普通页面时，可以使用打开H5页面，当链接中有下载指引或打开小程序由于部分内置浏览器功能不全可能导致打开异常，建议使用打开浏览器，请按需选择兜底类型。
    > - 华为：支持以上4种兜底
    > - 魅族：支持以上4种兜底
    > - 小米：不支持打开H5页面兜底
    > - OPPO：不支持打开快应用兜底
    > - VIVO：不支持打开快应用兜底
    > - 三星：不支持打开应用市场和打开浏览器。当创建的模板仅包含三星厂商时，兜底URL不支持打开浏览器和打开应用市场；当创建的模板包含三星和其它厂商时，以其它厂商的限制为准，三星的兜底链接将不生效
  --pages.[N].contents.[N].action.floor_url
    optional    string    body    兜底URL。支持快应用deeplink或H5的HTTPS网址，不能超过1000个字。
    
    > - action_type=OPEN_APP为选填，其他类型不填
    > - 兜底类型为0时，可不填
    > - 当兜底类型为2并且提交厂商列表中包含OPPO厂商时为必填
  --pages.[N].contents.[N].action.latitude
    optional    string    body    地图纬度。
    
    > action_type=OPEN_MAP为必填。不能超过20个字符。示例：22.548804。
  --pages.[N].contents.[N].action.longitude
    optional    string    body    地图经度。
    
    > action_type=OPEN_MAP为必填。不能超过20个字符。示例：113.941618。
  --pages.[N].contents.[N].action.mode
    optional    integer    body    弹窗模态。
    
    - 0：模态（默认）
    - 1：非模态（暂不支持）
    
    > action_type=OPEN_POPUP为必填。
  --pages.[N].contents.[N].action.package_name
    optional    string    body    包名。
    
    > action_type=OPEN_APP为必填。不能超过50个字符。示例：com.xxxx.service.koomsg。
  --pages.[N].contents.[N].action.subject
    optional    string    body    邮件标题。
    
    > action_type=OPEN_EMAIL为必填。不能超过100个字符。示例：618活动促销。
  --pages.[N].contents.[N].action.target
    optional    string    body    此字段根据action_type对应不同的含义，具体对应如下。
    
    - action_type=OPEN_URL：表示H5访问地址。必须为HTTPS，支持含动态参数。字符长度为1-1000。示例：https://XXXXX/${param1}
    - action_type=OPEN_QUICK：表示快应用deeplink地址。支持含动态参数，字符长度为1-1000。示例：hap://app/xxx/${param1}
    - action_type=OPEN_APP：表示APP的deeplink地址。支持含动态参数，字符长度为1-1000。示例：weixin://
    - action_type=DIAL_PHONE：表示电话号码。不能超过20个字符。示例：18600000000
    - action_type=OPEN_SMS：表示电话号码。不能超过20个字符。示例：18600000000
    - action_type=OPEN_EMAIL：表示邮箱地址。不能超过100个字符。示例：1046520406@qq.com
    - action_type=OPEN_SCHEDULE：表示日程标题。不能超过100个字符。示例：日常需求评审
    - action_type=OPEN_MAP：表示位置名。不能超过100个字符。示例：龙泰利科技大厦
    - action_type=OPEN_BROWSER：表示网址。支持HTTPS或HTTP，支持含动态参数，不能超过1000个字符。示例：https://XXXXX/${param1}
    - action_type=OPEN_POPUP：表示弹窗标题。不能超过30个字符。参数示例：xxx商品
    - action_type=COPY_PARAMETER：表示复制的内容。支持含动态参数，不能超过20个字符。复制验证码示例：83721
    - action_type=VIEW_PIC：表示要打开的大图ID。配置在打开大图的资源地址与模板上的图片资源地址一致。如果模板资源类型是ID，则传ID，如果是资源地址，则使用资源地址。最大长度不能超过1000个字符。例如：当src_type为1时，传入ID：691996319597764608。当src_type为2时，使用资源地址：https://www.xxxx.cn/src/image/head.jpg
  --pages.[N].contents.[N].action.text_button
    optional    string    body    按钮展示文本。
    
    > action_type=OPEN_POPUP为必填。不能超过12个字符。示例：确定。
  --pages.[N].contents.[N].action_type
    optional    string    body    功能类型。
    
    - OPEN_URL：表示跳转H5
    - OPEN_QUICK：表示跳转快应用
    - OPEN_APP：表示跳转APP
    - DIAL_PHONE：表示拉起拨号盘
    - OPEN_SMS：表示新建短信息
    - OPEN_EMAIL：表示打开邮箱
    - OPEN_SCHEDULE：表示新建日程
    - OPEN_MAP：表示位置定位
    - OPEN_BROWSER：表示打开浏览器
    - OPEN_POPUP：表示弹窗
    - COPY_PARAMETER：表示复制
    - VIEW_PIC：表示打开大图
    
    > - type为Image和Button时为必填项，必须绑定事件
    > - type为其他类型时则不必填
    > - OPPO厂商点击事件类型只支持打开浏览器、打开快应用、打开APP、跳转H5
    > - VIVO厂商点击事件类型不支持打开邮箱、打开地图
    > - MEIZU厂商点击事件类型不支持打开大图
    > - 横滑类1、横滑类2版式的图片不支持绑定事件，默认与按钮事件一致
    > - 三星厂商点击事件类型不支持新建日程、打开大图
  --pages.[N].contents.[N].button_type
    optional    string    body    当模板为电商领券类竖版，即card_id为EcommerceCouponVertical时用于指定按钮类型，具体使用可参考创建电商领券类竖版模板请求示例。
    - static：静态按钮
    - dynamic：动态按钮
  --pages.[N].contents.[N].content
    optional    string    body    资源类型为Text或Button时，为必填。文本长度限制请按智能短信模板版式格式标准。
    
    > 智能信息模板标准版式要求可登录KooMessage控制台，在创建智能信息模板中查看。
  --pages.[N].contents.[N].content_child
    optional    string    body    子内容。非必填，文本长度限制请参考智能信息模板标准版式要求。
    
    > 智能信息模板标准版式要求可登录KooMessage控制台，在创建智能信息模板中查看。
  --pages.[N].contents.[N].cover
    optional    string    body    视频封面。
    > 资源类型为Video时，为必填。
    > - 如上src_type为1，即资源ID时，参数填入上传模板素材接口中返回的aim_resource_id，如：691996319597764608
    > - 如上src_type为2，即资源地址时，参数填写资源完整的URL，最大长度不超过1000个字符
  --pages.[N].contents.[N].currency_display
    optional    integer    body    是否显示货币符号。
    
    - 0：隐藏 
    - 1：可见
    
    > 当模板为电商类时是否显示￥符号，默认可见。
  --pages.[N].contents.[N].is_text_title
    optional    string    body    是否为文本标题。
    
    - true：是
    - false：不是
    
    > 不填默认为false。
  --pages.[N].contents.[N].oppo_background
    optional    string    body    OPPO红包背景。
    
    > - 当src_type为1时，即资源ID时，参数填入上传模板素材接口中返回的aim_resource_id，如：691996319597764608
    > - 当src_type为2时，即资源地址时，参数填写资源完整的URL，最大长度不超过1000个字符
    >- 当模板为红包类，即card_id为RedPacket时用于指定OPPO厂商红包背景图，具体使用可参考创建红包类模板请求示例
  --pages.[N].contents.[N].ratio
    optional    string    body    表示短视频模板视频和封面的宽高比。即card_id为ShortVideo时，此项有值。
    - threeToFour: 宽高比为3:4
    - oneToOne: 宽高比为1:1
  --pages.[N].contents.[N].src
    optional    string    body    资源来源，资源类型为Image或Video时，为必填，通过设置视频模板封面图接口设置视频封面。
    > - 如上src_type为1，即资源ID时，参数填入上传模板素材接口中返回的aim_resource_id，如：691996319597764608 > - 如上src_type为2，即资源地址时，参数填写资源完整的URL，最大长度不超过1000个字符
  --pages.[N].contents.[N].src_type
    optional    integer    body    src类型。资源类型为Image或Video时，该项为必填项。
    - 1：指资源ID 
    - 2：指资源地址
    
    > src_type为2，即资源地址时，src或cover内容必须是存储在客户侧服务器上的资源地址。
  --pages.[N].contents.[N].visible
    optional    integer    body    组件是否可见。
    - 0：隐藏（某些组件可设置隐藏）
    - 1：可见
    
    > 目前仅针对电商多商品（Ecommerce）、多卡券（CardVouchers）、增强机票类（PlaneTrip）这三种版式起效。
  --pages.[N].contents.[N].vivo_background
    optional    string    body    VIVO红包背景。
    
    > - 当src_type为1时，即资源ID时，参数填入上传模板素材接口中返回的aim_resource_id，如：691996319597764608
    > - 当src_type为2时，即资源地址时，参数填写资源完整的URL，最大长度不超过1000个字符
  --params.[N].example
    optional    string    body    参数示例，动态参数对应的示例，不能大于100个字符。
  --params.[N].name
    optional    string    body    动态参数名称。示例：${param1}。
  --params.[N].type
    optional    integer    body    动态参数类型。1：表示文本类型。
  --scene
    optional    string    body    模板使用场景类型。
  --sms_example
    optional    string    body    要发送的原始文本消息示例。
  --sms_signs.[N]
    optional    array<string>    body    短信签名。
  --sms_template
    optional    string    body    短信原文模板。参数示例：尊敬的客户，截至[文本0-20]，您本月国内通用流量已使用[数字0-4]GB，使用到[数字0-4]GB ，整体上网速度将不高于[数字0-2]Mbps。您可点击[字母0-20]获取[文本0-20]。
    
    > - 正则类型仅支持文本、字母、数字三种，且长度最大为99，且中括号为英文中括号。静态短信文案加正则动态文案最大值的总字数不超过370个字符
    > - 选择厂商包含VIVO时，此参数必填
  --sub_type
    optional    integer    body    版式子类型。
    > - 当card_id为RedPacket和RedPacketPersonal时，sub_type用于设置按钮样式，1表示静态按钮，2表示动态按钮。目前仅华为厂商支持动态按钮。
    > - 当card_id为ECImageAndText时，sub_type用于设置左右按钮组合颜色，默认值为1，1表示左边按钮为橙色，右边按钮为红色；2表示左边按钮为绿色，右边按钮为黄色；3表示左边按钮为绿色，右边按钮为蓝色；4表示左边按钮为紫色，右边按钮为蓝色；5表示左边按钮为黑色，右边按钮为玫粉色。仅华为厂商支持sub_type取值为2、3、4、5。
    > - 当card_id为CarouselVerticalImage时，sub_type用于设置按钮颜色，1表示蓝色(默认颜色)、2表示黑色、3表示紫色、4表示金色、5表示粉色、6表示玫粉。仅华为厂商支持sub_type取值为2、3、4、5、6。
    > - 当card_id为CardVoucher时，sub_type用于设置按钮样式，1表示静态按钮，2表示动态按钮。目前仅华为厂商支持动态按钮。
    > - 当card_id为ShortVideoImage时，sub_type用于设置是否显示播放图标，1表示不显示，2表示显示。
    > - 当card_id为EcommerceCouponVertical和EcommerceCouponHorizontal时，sub_type用于设置卡券区是否隐藏。sub_type设置为1，卡券区（position_number为4~7）的visible设置为1，且卡券区（position_number为7）的button_type设置为static或dynamic时，显示卡券区；sub_type设置为2，卡券区（position_number为4~7）的visible设置为0，且卡券区（position_number为7）的button_type设置为空值或不带该字段时，卡券区被隐藏。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreateAimPersonalTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreateAimPersonalTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "card_id": "string",
    "factorys": [
      {
        "factory_type": "string",
        "state": 0
      }
    ],
    "pages": [
      {
        "contents": [
          {
            "action": {
              "address": "string",
              "begin_time": "1970-01-01 00:00:00",
              "body": "string",
              "content": "string",
              "description": "string",
              "end_time": "1970-01-01 00:00:00",
              "floor_type": 0,
              "floor_url": "string",
              "latitude": "string",
              "longitude": "string",
              "mode": 0,
              "package_name": "com.xxxx.service.koomsg",
              "subject": "string",
              "target": "string",
              "text_button": "string"
            },
            "action_type": "string",
            "button_type": "string",
            "content": "string",
            "content_child": "string",
            "cover": "string",
            "currency_display": 0,
            "is_text_title": "string",
            "oppo_background": "string",
            "position_number": 0,
            "ratio": "string",
            "src": "string",
            "src_type": 0,
            "type": "string",
            "visible": 0,
            "vivo_background": "string"
          }
        ],
        "page_order": 0
      }
    ],
    "params": [
      {
        "example": "string",
        "name": "${param1}",
        "type": 0
      }
    ],
    "scene": "string",
    "sms_example": "string",
    "sms_signs": [
      {}
    ],
    "sms_template": "string",
    "sub_type": 0,
    "tpl_name": "string",
    "use_id": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreateAimPersonalTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.tpl_id
    string    智能信息模板ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "tpl_id": "600000001"
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
