# RunQueryAudioModerationJob

查询音频内容审核作业

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/moderation/audio/jobs/{{job_id}}`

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
hcloud Moderation RunQueryAudioModerationJob --cli-profile=profileName --project_id=value --job_id=value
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
    string    音频审核结果是否通过。
    block：包含敏感信息，不通过
    pass：不包含敏感信息，通过
    review：需要人工复检
  result.details.[N].start_time
    number    音频片段开始时间
  result.details.[N].suggestion
    string    音频片段审核处理建议：
    block：包含敏感信息，不通过
    review：需要人工复检
  result.details.[N].end_time
    number    音频片段结束时间
  result.details.[N].label
    string    音频片段标签
  result.details.[N].audio_text
    string    音频片段文本内容
  result.details.[N].segments.[N].segment
    string    命中的风险片段
  result.audio_text
    string    音频文本内容
  request_params.event_type
    string    创建作业时传的event_type参数
  request_params.data.url
    string    -
  request_params.callback
    string    创建作业时传的callback参数
  request_params.categories.[N]
    array<string>    创建作业时传的categories参数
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
  "create_time": "2022-06-20 11:05:29",
  "job_id": "01655654400_ad96b30f58cc40e8968e53f1f1e80021",
  "request_id": "2419446b1fe14203f64e4018d12db3dd",
  "request_params": {
    "callback": "http://xxx",
    "categories": [
      "porn",
      "ad"
    ],
    "data": {
      "url": "https://xxxx.wav"
    },
    "event_type": "default"
  },
  "result": {
    "audio_text": "xxxxxx",
    "details": [
      {
        "audio_text": "xxxx",
        "end_time": 10,
        "label": "politics",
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
        "start_time": 0,
        "suggestion": "block"
      },
      {
        "audio_text": "xxx",
        "end_time": 40,
        "label": "politics",
        "segments": [
          {
            "segment": "xx"
          }
        ],
        "start_time": 30,
        "suggestion": "block"
      }
    ],
    "suggestion": "block"
  },
  "status": "succeeded",
  "update_time": "2022-06-20 11:07:08"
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
