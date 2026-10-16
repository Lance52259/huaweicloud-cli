# RunCreateAudioStreamModerationJob

创建音频流内容审核作业，创建成功会将作业ID返回给用户

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/audio-stream/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --callback
    required    string    body    回调http接口，服务将根据该字段回调通知用户审核结果，流未结束时，回调审核违规内容，流结束时，审核片段违规或不违规都将回调客户端。
    回调内容如下：
    ```
    {
        "job_id":"xxxxxx",
        "status":"running", //running - 审核中，succeeded - 审核完成，failed - 审核失败
        "request_id":"2419446b1fe14203f64e4018d12db3dd",
        "create_time":"2022-07-30T08:57:11.011Z",
        "update_time":"2022-07-30T08:57:14.014Z",
        "result":{
            "suggestion":"block",
            "details":[
                {
                    "suggestion":"block",
                    "label":"politics",
                    "audio_text":"xxxx",
                    "start_time":"2022-07-30T08:57:11.011Z",	// 当前音频片段开始的绝对时间
                    "end_time":"2022-07-30T08:57:21.011Z",     // 当前音频片段结束的绝对时间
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
            ],
            "request_params":{
                "event_type":"default",
                "data":{
                    "url":"rtmp://xxxx"
                },
                "callback":"http://xxx",
                "categories":[
                    "porn",
                    "ad"
                ]
            }
        }
    }
  --categories.[N]
    required    array<string>    body    需要检测的风险类型，列表不能为空。
    porn：涉黄检测
    politics: 涉政检测
    abuse: 辱骂检测
    ad: 广告检测
    moan: 娇喘检测
  --data.url
    required    string    body    音频流url地址，支持rtmp、rtmps、hls、http、https等主流协议。
  --event_type
    required    string    body    事件类型，可选值如下：
    default：默认事件
    audiobook：有声书
    education：教育音频
    game：游戏语音房
    live：秀场直播
    ecommerce：电商直播
    voiceroom：交友语音房
    private：私密语音聊天
  --data.language
    optional    string    body    指定音频流中语种类型 zh: 中文,默认值为zh
  --data.return_all_results
    optional    boolean    body    返回音频片段结果的策略。可选值如下：
    false：返回风险等级为非pass的音频片段结果
    true：返回所有风险等级的音频片段结果
    说明：
    1. 默认值为false；
    2. 每隔10秒返回一次最近10秒音频流的审核结果。
  --seed
    optional    string    body    用于回调通知时校验请求由华为云内容安全服务发起，由您自定义。随机字符串，由英文字母、数字、下划线组成，不超过64个字符。
    说明：当seed非空时，headers中将包含X-Auth-Signature字段，字段的值使用HmacSHA256算法生成，待加密字符串由create_time、job_id、request_id、seed按照顺序拼接而成，密钥为seed。
```

## 请求示例

1. 执行 `hcloud Moderation RunCreateAudioStreamModerationJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation RunCreateAudioStreamModerationJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "callback": "value",
    "categories": [
      {}
    ],
    "data": {
      "language": "value",
      "return_all_results": true,
      "url": "value"
    },
    "event_type": "value",
    "seed": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Moderation RunCreateAudioStreamModerationJob --cli-profile=profileName --cli-jsonInput=request.json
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
