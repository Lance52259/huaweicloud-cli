# RunQueryVideoModerationJob

查询视频审核作业处理状态与结果，并将识别结果返回给用户

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/moderation/video/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    创建作业成功时，接口返回的job_id。
```

## 请求示例

```bash
hcloud Moderation RunQueryVideoModerationJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
  job_id
    string    作业id
  status
    string    作业状态，可取值有： 
    running: 正在运行
    succeeded: 运行成功 
    failed: 运行失败
  request_params.data.url
    string    创建作业时传的url参数
  request_params.data.frame_interval
    integer    创建作业时传的frame_interval参数，默认为5秒截取一帧
  request_params.event_type
    string    创建作业时传的event_type参数
  request_params.image_categories.[N]
    array<string>    创建作业时传的image_categories参数
  request_params.audio_categories.[N]
    array<string>    创建作业时传的audio_categories参数
  request_params.callback
    string    创建作业时传的callback参数
  create_time
    string    作业创建时间
  update_time
    string    作业更新时间
  result.suggestion
    string    视频审核结果是否通过。
    block：包含敏感信息，不通过 
    review：需要人工复检
    pass：不包含敏感信息，通过
  result.image_detail.[N].suggestion
    string    图像审核结果是否通过。
    block：包含敏感信息，不通过 
    review：需要人工复检
  result.image_detail.[N].category
    string    检测结果的一级标签。 支持category列表如下：
    politics: 涉政 
    terrorism: 暴恐 
    porn: 色情 
    image_text: 图文审核
  result.image_detail.[N].ocr_text
    string    图文审核检测出的文本，只有在category参数配置image_text且检测出文本时展示该字段。
  result.image_detail.[N].time
    number    截帧在视频文件中的时间，单位为秒
  result.image_detail.[N].detail.[N].confidence
    number    置信度，可选值在0-1之间，值越大，可信度越高。
  result.image_detail.[N].detail.[N].category
    string    检测结果的一级标签。 支持category列表如下：
    politics: 涉政 
    terrorism: 暴恐 
    porn: 色情 
    image_text: 图文审核
  result.image_detail.[N].detail.[N].suggestion
    string    审核结果是否通过。 
    block：包含敏感信息，不通过 
    review：需要人工复检
  result.image_detail.[N].detail.[N].label
    string    识别的详细标签。
  result.image_detail.[N].detail.[N].face_location.top_left_x
    integer    检测出人脸的左上角横坐标。
  result.image_detail.[N].detail.[N].face_location.top_left_y
    integer    检测出人脸的左上角纵坐标。
  result.image_detail.[N].detail.[N].face_location.bottom_right_x
    integer    检测出人脸的右下角横坐标。
  result.image_detail.[N].detail.[N].face_location.bottom_right_y
    integer    检测出人脸的右下角纵坐标。
  result.image_detail.[N].detail.[N].qr_location.top_left_x
    integer    检测出的二维码左上角横坐标。
  result.image_detail.[N].detail.[N].qr_location.top_left_y
    integer    检测出的二维码左上角纵坐标。
  result.image_detail.[N].detail.[N].qr_location.bottom_right_x
    integer    检测出的二维码右下角横坐标。
  result.image_detail.[N].detail.[N].qr_location.bottom_right_y
    integer    检测出的二维码右下角纵坐标。
  result.image_detail.[N].detail.[N].qr_content
    string    图片中二维码指向的链接，当请求参数categories中包含image_text时存在。
  result.image_detail.[N].detail.[N].segments.[N].segment
    string    命中的风险片段
  result.audio_detail.[N].suggestion
    string    音频片段审核结果是否通过。
    block：包含敏感信息，不通过 
    review：需要人工复检
  result.audio_detail.[N].label
    string    音频片段检测标签，选取detail中置信度最大的标签，可取值如下：
    politics: 涉政 
    terrorism: 暴恐 
    porn: 色情 
    ad: 广告
    ad_law: 广告法
    abuse: 辱骂
    ban: 违禁
    meaningless: 无意义
    moan: 娇喘
  result.audio_detail.[N].audio_text
    string    音频片段文本内容
  result.audio_detail.[N].end_time
    number    音频片段结束时间
  result.audio_detail.[N].start_time
    number    音频片段开始时间
  result.audio_detail.[N].detail.[N].confidence
    number    风险置信度
  result.audio_detail.[N].detail.[N].label
    string    风险标签
  result.audio_detail.[N].detail.[N].suggestion
    string    审核处理建议：
    block：包含敏感信息，不通过
    review：需要人工复检
  result.audio_detail.[N].detail.[N].segments.[N].segment
    string    命中的风险片段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-07-30T08:57:11.011Z",
  "job_id": "xxx",
  "request_id": "xxxx",
  "request_params": {
    "audio_categories": [
      "porn",
      "ad",
      "politics",
      "moan",
      "abuse"
    ],
    "callback": "xxx",
    "data": {
      "frame_interval": 5,
      "url": "xxxx"
    },
    "event_type": "default",
    "image_categories": [
      "porn",
      "politics",
      "terrorism",
      "image_text"
    ]
  },
  "result": {
    "audio_detail": [
      {
        "audio_text": "xxxxx",
        "detail": [
          {
            "confidence": 0.999117187582349,
            "label": "politics",
            "segments": [
              {
                "segment": "xxx"
              }
            ],
            "suggestion": "block"
          },
          {
            "confidence": 0.885117187582349,
            "label": "porn",
            "suggestion": "block"
          }
        ],
        "end_time": 10,
        "label": "politics",
        "start_time": 0,
        "suggestion": "block"
      }
    ],
    "image_detail": [
      {
        "category": "porn",
        "detail": [
          {
            "category": "porn",
            "confidence": 0.676015138626099,
            "label": "pornography",
            "suggestion": "block"
          },
          {
            "category": "porn",
            "confidence": 0.666015138626099,
            "label": "sexy_female",
            "suggestion": "review"
          },
          {
            "category": "politics",
            "confidence": 0.666015138626099,
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "politics",
            "confidence": 0.691423773765564,
            "face_location": {
              "bottom_right_x": 200,
              "bottom_right_y": 240,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "politics",
            "confidence": 0.691423773765564,
            "face_location": {
              "bottom_right_x": 100,
              "bottom_right_y": 2000,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "qr_code",
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "qr_code",
            "qr_content": "xxxxxxxxx",
            "qr_location": {
              "bottom_right_x": 100,
              "bottom_right_y": 2000,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "politics",
            "segments": [
              {
                "segment": "xxx"
              },
              {
                "segment": "xx"
              }
            ],
            "suggestion": "block"
          }
        ],
        "ocr_text": "123",
        "suggestion": "block",
        "time": 0
      }
    ],
    "suggestion": "block"
  },
  "status": "succeeded",
  "update_time": "2022-07-30T08:57:14.014Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0030",
  "error_msg": "Job not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
