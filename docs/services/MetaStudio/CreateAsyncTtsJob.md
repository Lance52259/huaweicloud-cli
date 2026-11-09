# CreateAsyncTtsJob

该接口用于对外生成音频文件。每个预置音色的计费标准详见[预置音色计费标准](metastudio_02_0060.xml)。

> 使用本接口前，需要在MetaStudio控制台服务概览页面，开通“声音合成”的按需计费。
> 详细操作为：单击“声音合成”卡片中的“去开通”，在弹出的“开通按需计费服务提示”对话框中，勾选同意协议。单击“确定”，开通按需计费。
> 如需使用第三方声音进行语音合成，请购买出门问问声音套餐，操作请参考《用户指南》的“购买出门问问声音套餐”章节。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ttsc/async-jobs`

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
  --text
    required    string    body    待合成文本
  --voice_asset_id
    required    string    body    音色ID，获取方式详见[获取音色ID](metastudio_02_0054.xml)。
    
    不同Region的计费标准详见[预置音色计费标准](metastudio_02_0060.xml)。
  --action_output_external_url
    optional    string    body    动作信息文件上传的外部URL
    > * 需要先申请开通白名单， 才允许将时间戳等文件上传到外部URL。
  --audio_format
    optional    string    body    输出音频文件格式。默认WAV。
    * WAV：wav格式。
    * MP3：mp3格式。
  --callback_config.callback_url
    optional    string    body    回调URL。
    回调请求body为json格式，带参数如下：
    status: FINISHED或ERROR或者WAITING
    job_id: 任务id
    audio_file_download_url: 音频文件路径
    subtitle_file_download_url: 字幕文件路径
    audio_duration: 音频时长（秒）
  --channels
    optional    integer    body    声道。（单声道|双声道）
    默认值1，最小值1，最大值2。
  --gen_srt
    optional    boolean    body    是否开启字幕
  --is_concurrent_resource
    optional    boolean    body    是否使用包周期路数资源进行计费
  --is_vocabulary_config_enable
    optional    boolean    body    是否应用当前租户的读法配置
  --need_timestamp
    optional    boolean    body    是否需要时间戳。false为不需要，true为需要返回时间戳信息。默认值为false。
  --output_external_url
    optional    string    body    音频文件上传的外部URL
    > * 需要先申请开通白名单， 才允许将音频等文件上传到外部URL。
  --pitch
    optional    integer    body    音高。
  --priority
    optional    integer    body    优先级（0-10），0为最高优先级，默认5
  --silence_flag
    optional    boolean    body    异常时是否返回静默音频流
  --silence_time_ms
    optional    integer    body    异常时返回的静默音频流时长，单位毫秒。
  --slice_segments
    optional    boolean    body    是否对文本进行分段
  --speed
    optional    integer    body    语速。
    * 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
    * 50表示0.5倍语速，100表示正常语速，200表示2倍语速。
  --srt_len
    optional    integer    body    字幕最大长度限制
  --srt_line_limit
    optional    integer    body    字幕行数限制，默认为1
  --srt_output_external_url
    optional    string    body    字幕文件上传的外部URL
    > * 需要先申请开通白名单， 才允许将字幕等文件上传到外部URL。
  --tts_text
    optional    string    body    发送给tts的待合成文本
  --volume
    optional    integer    body    音量。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateAsyncTtsJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateAsyncTtsJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_output_external_url": "https://{endpoint}/f40579bcc9f146f7aad308882a052295/415885a1f1f245389fe179a02f75d8a9?AccessKeyId=TO34W7XKB17XRAXO4ORG\u0026Expires=1705545755\u0026x-obs-security-token=gQpjbi1ub3J0aC00jMvnckIomHWumw8JQBkzk9yZgOH",
    "audio_format": "WAV",
    "callback_config": {
      "callback_url": "string"
    },
    "channels": 0,
    "gen_srt": true,
    "is_concurrent_resource": true,
    "is_vocabulary_config_enable": true,
    "need_timestamp": true,
    "output_external_url": "https://{endpoint}/f40579bcc9f146f7aad308882a052295/415885a1f1f245389fe179a02f75d8a9?AccessKeyId=TO34W7XKB17XRAXO4ORG\u0026Expires=1705545755\u0026x-obs-security-token=gQpjbi1ub3J0aC00jMvnckIomHWumw8JQBkzk9yZgOH",
    "pitch": 0,
    "priority": 5,
    "silence_flag": true,
    "silence_time_ms": 1000,
    "slice_segments": true,
    "speed": 0,
    "srt_len": 28,
    "srt_line_limit": 10,
    "srt_output_external_url": "https://{endpoint}/f40579bcc9f146f7aad308882a052295/415885a1f1f245389fe179a02f75d8a9?AccessKeyId=TO34W7XKB17XRAXO4ORG\u0026Expires=1705545755\u0026x-obs-security-token=gQpjbi1ub3J0aC00jMvnckIomHWumw8JQBkzk9yZgOH",
    "text": "string",
    "tts_text": "string",
    "voice_asset_id": "string",
    "volume": 100
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateAsyncTtsJob --cli-profile=profileName --cli-jsonInput=request.json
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
