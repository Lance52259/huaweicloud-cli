# BatchCheckImageSync

图像审核批量同步接口

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/image/batch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --urls.[N].data_id
    required    string    body    图片唯一标识。同一次请求中不可重复，由大小写英文字母、数字、下划线（_）、中划线（-）组成，不超过30个字符。
  --urls.[N].url
    required    string    body    图片url，目前支持：公网HTTP/HTTPS URL。
  --biz_type
    optional    string    body    用户在控制台界面创建的自定义审核策略名称。
    - 如果请求参数中包含biz_type则优先使用biztype。
    - 如果未传biz_type则event_type和categories为必传参数。
  --categories.[N]
    optional    array<string>    body    检测场景。可添加的检测场景如下：
    - terrorism：暴恐元素的检测。
    - porn：涉黄元素的检测。
    - politics：涉政人物的检测。
    - image_text：广告图文的检测。
    可通过配置上述场景，来完对应场景元素的检测。每个检测场景的检测次数会分类统计。
  --event_type
    optional    string    body    事件类型。可选值如下：
    - head_image：头像
    - album：相册
    - dynamic：动态
    - article：帖子
    - comment：评论
    - room_cover：房间封面
    - group_message：群聊图片
    - message：私聊图片
    - product：商品图片
  --image_text_config.black_glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义黑名单词库列表。
  --image_text_config.white_glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义白名单词库列表。
  --language
    optional    string    body    指定图片中文字语种类型。
    - zh: 中文
    默认值为zh，中国站仅支持zh。
```

## 请求示例

1. 执行 `hcloud Moderation BatchCheckImageSync --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation BatchCheckImageSync --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "biz_type": "value",
    "categories": [
      {}
    ],
    "event_type": "value",
    "image_text_config": {
      "black_glossary_names": [
        {}
      ],
      "white_glossary_names": [
        {}
      ]
    },
    "language": "value",
    "urls": [
      {
        "data_id": "value",
        "url": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Moderation BatchCheckImageSync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
  results.[N].suggestion
    string    审核结果是否通过。
    - block：包含敏感信息，不通过。
    - pass：不包含敏感信息，通过 。
    - review：需要人工复检。
  results.[N].category
    string    检测结果的一级标签。支持category列表如下：
    - terrorism: 暴恐
    - porn: 色情
    - image_text: 图文审核
  results.[N].details.[N].suggestion
    string    审核结果是否通过。
    block：包含敏感信息，不通过
    review：需要人工复检
  results.[N].details.[N].category
    string    检测结果的一级标签。
    支持category列表如下：
    terrorism: 暴恐
    porn: 色情
    image_text: 图文审核
  results.[N].details.[N].confidence
    number    置信度，可选值在0-1之间，值越大，可信度越高。
  results.[N].details.[N].face_location.top_left_x
    integer    检测出人脸的左上角横坐标。
  results.[N].details.[N].face_location.top_left_y
    integer    检测出人脸的左上角纵坐标。
  results.[N].details.[N].face_location.bottom_right_x
    integer    检测出人脸的右下角横坐标。
  results.[N].details.[N].face_location.bottom_right_y
    integer    检测出人脸的右下角纵坐标。
  results.[N].details.[N].qr_location.top_left_x
    integer    检测出的二维码左上角横坐标。
  results.[N].details.[N].qr_location.top_left_y
    integer    检测出的二维码左上角纵坐标。
  results.[N].details.[N].qr_location.bottom_right_x
    integer    检测出的二维码右下角横坐标。
  results.[N].details.[N].qr_location.bottom_right_y
    integer    检测出的二维码右下角纵坐标。
  results.[N].details.[N].qr_content
    string    图片中二维码指向的链接，当请求参数categories中包含image_text时存在。
  results.[N].details.[N].segments.[N].segment
    string    命中的风险片段
  results.[N].details.[N].segments.[N].glossary_name
    string    命中的自定义词库名称。
    命中自定义词库时，才会返回当前字段。
  results.[N].details.[N].label
    string    识别的详细标签。
  results.[N].ocr_text
    string    图文审核检测出的文本，只有在category参数配置image_text且检测出文本时展示该字段。
  results.[N].data_id
    string    图片唯一标识。同一次请求中不可重复，由大小写英文字母、数字、下划线（_）、中划线（-）组成，不超过30个字符。
  results.[N].error_code
    string    调用失败时的错误码，具体请参见错误码。 调用成功时无此字段。
  results.[N].error_msg
    string    调用失败时的错误信息。 调用成功时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "results": [
    {
      "category": "string",
      "data_id": "string",
      "details": [
        "string"
      ],
      "error_code": "string",
      "error_msg": "string",
      "ocr_text": "string",
      "suggestion": "string"
    }
  ]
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
