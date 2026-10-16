# RunQueryDocumentModerationJob

查询文档审核结果接口

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/moderation/document/jobs/{{job_id}}`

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
hcloud Moderation RunQueryDocumentModerationJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    作业id
  status
    string    作业状态，可取值有：
    running: 正在运行
    succeeded: 运行成功
    failed: 运行失败
  result.suggestion
    string    文档审核结果是否通过。
    block：包含敏感信息，不通过
    review：需要人工复检
    pass：不包含敏感信息，通过
  result.details.[N].suggestion
    string    当前内容片段的处置建议：
    block：包含敏感信息，不通过
    review：需要人工复检
  result.details.[N].type
    string    当前内容片段的类型，可取值有：
    text: 文本
    image: 图像
    video: 视频
  result.details.[N].label
    string    当前内容片段的风险类型：
    politics：涉政
    terrorism：暴恐
    porn：色情
    sexy：性感
    abuse：辱骂
    ad：广告
    qr_code：二维码
    watermark：水印
    meaningless：无意义
    ban：违禁
    bad_scene：不良场景
    moan：娇喘
  result.details.[N].index
    integer    当前处理的片段索引
  result.details.[N].text
    string    当前内容片段中的文本内容，仅当type为text时存在
  result.details.[N].start_position
    integer    当前文本内容片段在输入中的起始位置，仅当type为text时存在
  result.details.[N].end_position
    integer    当前文本内容片段在输入中的结束位置，仅当type为text时存在
  result.details.[N].image_url
    string    网页图片url，仅当type为image且文档格式为webpage时存在
  result.details.[N].segments.[N].segment
    string    命中的敏感词
  result.details.[N].video_image_details.[N].time
    number    截帧在视频文件中的时间，单位为秒
  result.details.[N].video_image_details.[N].suggestion
    string    截帧审核结果是否通过。
    block：包含敏感信息，不通过
    review：需要人工复检
  result.details.[N].video_image_details.[N].ocr_text
    string    截帧检测出的文本
  result.details.[N].video_image_details.[N].label
    string    识别的详细标签
  result.details.[N].video_image_details.[N].segments.[N].segment
    string    命中的风险片段
  result.details.[N].audio_details.[N].start_time
    number    音频片段开始时间
  result.details.[N].audio_details.[N].end_time
    number    音频片段结束时间
  result.details.[N].audio_details.[N].suggestion
    string    音频片段审核处理建议：
    block：包含敏感信息，不通过
    review：需要人工复检
  result.details.[N].audio_details.[N].audio_text
    string    音频片段文本内容
  result.details.[N].audio_details.[N].label
    string    音频片段标签
  result.details.[N].audio_details.[N].segments.[N].segment
    string    命中的风险片段
  request_params.data.url
    string    创建作业时传的url参数。目前支持：公网HTTP/HTTPS URL。
  request_params.data.format
    string    创建作业时传的format参数
  request_params.data.frame_interval
    integer    创建作业时传的frame_interval参数
  request_params.event_type
    string    创建作业时传的event_type参数
  request_params.image_categories.[N]
    array<string>    创建作业时传的image_categories参数
  request_params.text_categories.[N]
    array<string>    创建作业时传的text_categories参数
  request_params.video_image_categories.[N]
    array<string>    创建作业时传的video_image_categories参数
  request_params.audio_categories.[N]
    array<string>    创建作业时传的audio_categories参数
  request_params.callback
    string    创建作业时传的callback参数
  create_time
    string    作业创建时间
  update_time
    string    作业更新时间
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "xxxxxx",
  "request_params": {
    "callback": "http://xxx",
    "data": {
      "format": "pdf",
      "url": "https://xxxxx"
    },
    "event_type": "default",
    "image_categories": [
      "politics",
      "porn",
      "image_text",
      "terrorism"
    ],
    "text_categories": [
      "default"
    ]
  },
  "result": {
    "details": [
      {
        "end_position": 10,
        "index": 12,
        "label": "porn",
        "segments": [
          {
            "segment": "xxx"
          },
          {
            "segment": "xxx"
          },
          {
            "segment": "xxx"
          }
        ],
        "start_position": 1,
        "suggestion": "block",
        "text": "xxxxxxxxx",
        "type": "text"
      }
    ],
    "suggestion": "block"
  },
  "status": "succeeded"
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
