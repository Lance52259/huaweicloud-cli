# UpdateDigitalHumanBusinessCard

该接口用于更新数字人名片制作任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-human-business-cards/{{job_id}}`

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
  --job_id
    required    string    path    任务ID。
  --business_card_type
    required    string    body    数字人名片类型。
    * 2D_DIGITAL_HUMAN_CARD：分身数字人名片。
  --card_image_config.human_image
    required    string    body    人物照片，需要Base64编码。
  --card_templet_asset_id
    required    string    body    数字人名片模板资产ID，可以从资产库中查询。
  --callback_config.auth_type
    optional    string    body    认证类型。
    * NONE。URL中自带认证。
    * MSS_A。HMACSHA256签名模式，在URL中追加参数:secret,time_stamp。取值方式：secret=hmac_sha256(key, URI（callback_url）+ time_stamp)&time_stamp=hex(timestamp)
  --callback_config.callback_url
    optional    string    body    回调URL。
    
    回调请求body为json格式，带参数如下：
    
    result: SUCCEED或FAILED
    
    asset_id: 资产ID
    
    job_id: 任务
  --callback_config.key
    optional    string    body    密钥Key
  --card_image_config.authorize_use_human_image
    optional    boolean    body    授权使用照片
  --card_image_config.id_card_image1
    optional    string    body    身份证国徽面照片，需要Base64编码。
  --card_image_config.id_card_image2
    optional    string    body    身份证人像面照片，需要Base64编码。
  --card_image_config.logo_image
    optional    string    body    Logo图片，需要Base64编码。
  --card_text_config.address
    optional    string    body    地址。
  --card_text_config.company
    optional    string    body    企业或组织名称。
  --card_text_config.mail
    optional    string    body    电子邮件地址。
  --card_text_config.mobile_phone
    optional    string    body    手机号码。
  --card_text_config.name
    optional    string    body    姓名。
  --card_text_config.other1
    optional    string    body    其他信息1。可填写一些公司广告语等
  --card_text_config.other2
    optional    string    body    其他信息2。可填写一些公司广告语等
  --card_text_config.other3
    optional    string    body    其他信息3。可填写一些公司广告语等
  --card_text_config.phone
    optional    string    body    固话号码。
  --card_text_config.title
    optional    string    body    职位名称。
  --gender
    optional    string    body    性别。
    * MALE：男性
    * FEMALE：女性
  --introduction_audio_asset_id
    optional    string    body    自我介绍语音资产ID，用于驱动数字人口型。
    > * 介绍语音需要作为asset_type=AUDIO资产先上传至资产库。
    > * 使用时从资产库中查询。
  --introduction_text
    optional    string    body    自我介绍文本，用于驱动数字人口型。
  --introduction_type
    optional    string    body    自我介绍驱动方式。
    * TEXT: 文本驱动，即通过TTS合成语音。文本驱动需要填写introduction_text和voice_asset_id参数。
    * AUDIO: 语音驱动，需要在资产库中先上传语音资产。语音驱动需要填写introduction_audio_asset_id参数。
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --video_asset_name
    optional    string    body    输出名片视频资产名称。默认取card_name的值
  --voice_asset_id
    optional    string    body    音色资产ID，可以从资产库中查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio UpdateDigitalHumanBusinessCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateDigitalHumanBusinessCard --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_card_type": "2D_DIGITAL_HUMAN_CARD",
    "callback_config": {
      "auth_type": "NONE",
      "callback_url": "string",
      "key": "string"
    },
    "card_image_config": {
      "authorize_use_human_image": true,
      "human_image": "/9j/4AAQSkZJRgABAQEAYABg...",
      "id_card_image1": "/9j/4AAQSkZJRgABAQEAYABg...",
      "id_card_image2": "/9j/4AAQSkZJRgABAQEAYABg...",
      "logo_image": "/9j/4AAQSkZJRgABAQEASABIAAD..."
    },
    "card_templet_asset_id": "b5d295cdb345c11bd9f366c22cedefdc",
    "card_text_config": {
      "address": "浙江省杭州市滨江区江虹路410号",
      "company": "XXX公司",
      "mail": "yunsheng@example.com",
      "mobile_phone": "13978854987",
      "name": "云笙",
      "other1": "string",
      "other2": "string",
      "other3": "string",
      "phone": "0571-88601265",
      "title": "软件工程师"
    },
    "gender": "MALE",
    "introduction_audio_asset_id": "93769b5a-c8c6-4692-9c95-53933a1f0c93",
    "introduction_text": "你好，我是MetaStudio服务工程师，期待与您的合作。",
    "introduction_type": "TEXT",
    "review_config": {
      "no_need_review": true
    },
    "video_asset_name": "云笙的名片",
    "voice_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7a"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio UpdateDigitalHumanBusinessCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
