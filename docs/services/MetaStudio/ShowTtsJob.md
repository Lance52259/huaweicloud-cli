# ShowTtsJob

该接口用于获取TTS语音合成任务记录。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ttsc/tts-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --business_type
    optional    string    query    业务类型。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --job_id
    optional    string    query    任务ID。
  --job_type
    optional    string    query    任务类型。
    * AUDITION：试听任务
    * ASYNC_JOB：异步任务
    * WEBSOCKET：websocket接口合成任务
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --tts_service_enum
    optional    string    query    tts版本。
    * TTS_LLM: 530大模型（V7版本）
    * TTS_LLM_VC：530大模型VC版本（V7版本）
    * TTS_LAB：lab小模型（V5版本）
    * TTS_LAB_GPU：lab小模型GPU版本（V5版本）
    * GPU_CLONE：V4模型
    * TTS_LLM_VQ：VQ模型（V10版本）
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowTtsJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowTtsJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "business_type": "value",
    "create_since": "value",
    "create_until": "value",
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "tts_service_enum": "value"
  }
}
```

```bash
hcloud MetaStudio ShowTtsJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数。
  data.[N].job_id
    string    任务ID。
  data.[N].websocket_job_id
    string    websocket任务ID。
  data.[N].asset_id
    string    音色ID
  data.[N].tts_service_enum
    string    声音版本
  data.[N].text_length
    integer    文本长度
  data.[N].create_time
    string    任务创建时间。
  data.[N].audio_format
    string    输出音频文件格式。默认WAV。
    * WAV：wav格式。
    * MP3：mp3格式。
    * PCM：pcm格式。
  data.[N].need_timestamp
    boolean    是否需要时间戳。false为不需要，true为需要返回时间戳信息。默认值为false。
  data.[N].gen_srt
    boolean    是否开启字幕
  data.[N].job_type
    string    任务类型。
    * PRELOAD：预加载任务
    * WEBSOCKET：websocket接口任务
    * ASYNC_JOB：异步任务
    * AUDITION：试听任务
  data.[N].job_state
    string    任务状态。
    * WAITING：等待中
    * PROCESSING：合成中
    * FAILED：合成失败
    * SUCCEED：合成成功
  data.[N].fail_msg
    string    任务合成错误信息
  data.[N].files.[N].audio_file_url
    string    音频文件下载链接，有效期为1个小时。
  data.[N].files.[N].audio_info_file_url
    string    时间戳文件下载链接，有效期为1个小时。
  data.[N].files.[N].audio_srt_file_url
    string    字幕文件下载链接，有效期为1个小时。
  data.[N].files.[N].audio_action_file_url
    string    动作分析文件下载链接，有效期为1个小时。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "asset_id": "98263xxxxxx34253880a6ff431xxxxxx",
      "files": [
        {
          "audio_file_url": "https://xxx"
        }
      ],
      "job_state": "SUCCEED",
      "job_type": "WEBSOCKET",
      "text_length": 3492
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
