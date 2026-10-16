# RunCreateVideoStreamModerationJob

创建视频流内容审核作业，创建成功会将作业ID返回给用户

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/video-stream/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --callback
    required    string    body    回调http接口，回调内容如下：
    ```{
        "job_id":"xxxxxx",
        "status":"running", //running - 审核中，succeeded - 审核完成，failed - 审核失败
        "request_id":"2419446b1fe14203f64e4018d12db3dd",
        "craete_time":"2022-07-30T08:57:11.011Z",
        "update_time":"2022-07-30T08:57:14.014Z",
        "result":{
            "suggestion":"block",
            "audio_detail":[
                {
                    "suggestion":"block",
                    "label":"politics",
                    "audio_text":"xxxx",
                    "detail":[
                        {
                            "confidence":1,
                            "suggestion":"block",
                            "label":"politics",
                            "segments":[
                                {
                                    "segment":"xxx"
                                },
                                {
                                    "segment":"xxx"
                                },
                                {
                                    "segment":"xxx"
                                }
                            ]
                        }
                    ]
                }
            ],
            "image_detail":[
                {
                    "suggestion":"block",
                    "category":"xxx",
                    "time":"xxx", // 视频流截帧图片发生的绝对时间
                    "detail":[
                        {
                            "face_location":{
                                "bottom_right_x":247,
                                "bottom_right_y":191,
                                "top_left_y":79,
                                "top_left_x":160
                            },
                            "confidence":1,
                            "suggestion":"block",
                            "label":"xxx",
                            "category":"xxx"
                        },
                        {
                            "qr_content":"xxx",
                            "confidence":"xxx",
                            "suggestion":"xxx",
                            "label":"xxx",
                            "category":"xxx",
                            "qr_location":{
                                "bottom_right_x":554,
                                "bottom_right_y":842,
                                "top_left_y":426,
                                "top_left_x":140
                            }
                        },
                        {
                            "confidence":1,
                            "suggestion":"block",
                            "label":"politics",
                            "category":"image_text",
                            "segments":[
                                {
                                    "segment":"x"
                                },
                                {
                                    "segment":"xxx"
                                },
                                {
                                    "segment":"xx"
                                },
                                {
                                    "segment":"x"
                                },
                                {
                                    "segment":"xxxx"
                                }
                            ]
                        }
                    ]
                }
            ]
        },
        "request_params":{
            "data":{
                "url":"rtmp://xxxx",
                "frame_interval":3
            },
            "event_type":"default",
            "image_categories":[
                "politics",
                "porn",
                "image_text",
                "terrorism"
            ],
            "audio_categories":[
                "porn",
                "ad",
                "politics",
                "moan",
                "abuse"
            ],
            "callback":"http://xxx/callback"
        }
    }
  --data.url
    required    string    body    视频流url，支持rtmp、rtmps、hls、http、https等主流协议。
  --event_type
    required    string    body    事件类型，可选值如下：
    default：默认事件
  --image_categories.[N]
    required    array<string>    body    视频流中画面需要检测的风险类型，列表不能为空。
    porn：鉴黄内容的检测
    terrorism：涉政暴恐内容的检测
    politics：政治敏感人物内容的检测
    image_text：图文违规内容的检测（检测图片中出现的广告、色情、暴恐、涉政的文字违规内容以及二维码内容）
  --audio_categories.[N]
    optional    array<string>    body    视频流中音频需要检测的风险类型，不传或为空时表示不审核音频维度。
    porn：涉黄检测
    politics: 涉政检测
    abuse: 辱骂检测
    ad: 广告检测
    moan: 娇喘检测
  --data.frame_interval
    optional    integer    body    截帧频率间隔，单位为秒，取值范围为1~60s；若不传递默认5s截帧一次
  --seed
    optional    string    body    用于回调通知时校验请求由华为云内容安全服务发起，由您自定义。随机字符串，由英文字母、数字、下划线组成，不超过64个字符。
    说明：当seed非空时，headers中将包含X-Auth-Signature字段，字段的值使用HmacSHA256算法生成，待加密字符串由create_time、job_id、request_id、seed按照顺序拼接而成，密钥为seed。
```

## 请求示例

1. 执行 `hcloud Moderation RunCreateVideoStreamModerationJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation RunCreateVideoStreamModerationJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audio_categories": [
      {}
    ],
    "callback": "value",
    "data": {
      "frame_interval": 1,
      "url": "value"
    },
    "event_type": "value",
    "image_categories": [
      {}
    ],
    "seed": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Moderation RunCreateVideoStreamModerationJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
  job_id
    string    作业唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "01661356800_7c0fe871f80543358917e4faebca4a48",
  "request_id": "07490f57ac5e034c077ab25b5f9e1da5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0401",
  "error_msg": "The input parameter event_type is incorrect."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
