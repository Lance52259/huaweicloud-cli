# CheckImageModeration

分析并识别用户上传的图像内容是否有敏感内容（如涉及暴恐元素、涉黄内容等），并将识别结果返回给用户。

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。Moderation支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：[进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面,](tag:hc)[进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面,](tag:hk)单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用Moderation服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用Moderation服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用Moderation服务，账单的企业项目会被分类到"default"中。
  --biz_type
    optional    string    body    自定义审核策略名称，可在控制台配置;如果请求参数中传了biz_type则优先使用biz_type,如果用户没传biz_type则event_type和categories必须传。
  --categories.[N]
    optional    array<string>    body    检测场景。可添加的检测场景如下：
    - terrorism：暴恐元素的检测。
    - porn：涉黄元素的检测。
    - image_text：广告图文的检测。
    - politics: 涉政人物的检测。
    - 可通过配置上述场景，来完对应场景元素的检测。
    > 每个检测场景的检测次数会分类统计。
  --event_type
    optional    string    body    事件类型。
    可选值如下：
    head_image：头像
    album：相册
    dynamic：动态
    article：帖子
    comment：评论
    room_cover：房间封面
    group_message：群聊图片
    message：私聊图片
    product：商品图片
  --image
    optional    string    body    与url二选一，图片文件Base64编码字符串，要求base64编码后大小不超过10M，支持JPG/PNG/JPEG/WEBP/GIF/TIFF/TIF/HEIF等格式。
  --image_text_config.black_glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义黑名单词库列表。
  --image_text_config.white_glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义白名单词库列表。
  --language
    optional    string    body    可指定图片中文字语种类型
  --url
    optional    string    body    图片url, 与image二选一，目前支持：
    - 公网HTTP/HTTPS URL
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Moderation CheckImageModeration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation CheckImageModeration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "biz_type": "test_type",
    "categories": [
      {}
    ],
    "event_type": "comment",
    "image": "/9j/4QO3RXhpZgAATU0AKgAAAAgADQEDAAMAAAABAAYAAAEBAAQAAAABAAAKawEPAAIAAAAFAAAAqgESAAMAAAABAAAAAAEyAAIAAAAUAAAArwEbAAUAAAABAAAAwwEaAAUAAAABAAAAywEAAAQAAAABAAAH0AEQAAIAAAAIAAAA0wExAAIAAAAcAAAA2wITAAMAAAABAAIAAIdpAAQAAAABAAAA9wEoAAMAAAABAAIAAAAAAABPUFBPADIwMTk6MDg6MjAgMTE6NDM6NTUAAAAASAAAAAEAAABIAAAAAU9QUE8gQTkATWVkaWFUZWsgQ2FtZXJhIEFwcGxpY2F0aW9uAAAbkAAAAgAAAAUAAAJBkgQACgAA",
    "image_text_config": {
      "black_glossary_names": [
        {}
      ],
      "white_glossary_names": [
        {}
      ]
    },
    "language": "zh",
    "url": "http://xxxxxx.com/qweqeqeqzzxfdwef.jpg"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Moderation CheckImageModeration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
  result.suggestion
    string    审核结果是否通过。
    
    block：包含敏感信息，不通过
    
    pass：不包含敏感信息，通过
    
    review：需要人工复检
  result.category
    string    检测结果的一级标签。
    支持category列表如下：
    terrorism: 暴恐
    porn: 色情
    image_text: 图文审核
  result.details.[N].suggestion
    string    审核结果是否通过。
    block：包含敏感信息，不通过
    review：需要人工复检
  result.details.[N].category
    string    检测结果的一级标签。
    支持category列表如下：
    terrorism: 暴恐
    porn: 色情
    image_text: 图文审核
  result.details.[N].confidence
    number    置信度，可选值在0-1之间，值越大，可信度越高。
  result.details.[N].face_location.top_left_x
    integer    检测出人脸的左上角横坐标。
  result.details.[N].face_location.top_left_y
    integer    检测出人脸的左上角纵坐标。
  result.details.[N].face_location.bottom_right_x
    integer    检测出人脸的右下角横坐标。
  result.details.[N].face_location.bottom_right_y
    integer    检测出人脸的右下角纵坐标。
  result.details.[N].qr_location.top_left_x
    integer    检测出的二维码左上角横坐标。
  result.details.[N].qr_location.top_left_y
    integer    检测出的二维码左上角纵坐标。
  result.details.[N].qr_location.bottom_right_x
    integer    检测出的二维码右下角横坐标。
  result.details.[N].qr_location.bottom_right_y
    integer    检测出的二维码右下角纵坐标。
  result.details.[N].qr_content
    string    图片中二维码指向的链接，当请求参数categories中包含image_text时存在。
  result.details.[N].segments.[N].segment
    string    命中的风险片段
  result.details.[N].segments.[N].glossary_name
    string    命中的自定义词库名称。
    命中自定义词库时，才会返回当前字段。
  result.details.[N].label
    string    识别的详细标签。
  result.ocr_text
    string    图文审核检测出的文本，只有在category参数配置image_text且检测出文本时展示该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "53f9719c3730d1169e47403d5c8a9473",
  "result": {
    "category": "porn",
    "details": [
      {
        "category": "porn",
        "confidence": 0.9934315,
        "label": "sexy_female",
        "suggestion": "review"
      },
      {
        "category": "porn",
        "confidence": 0.99798274,
        "label": "intimacy",
        "suggestion": "review"
      }
    ],
    "suggestion": "review"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0402",
  "error_msg": "The image format is not supported."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
