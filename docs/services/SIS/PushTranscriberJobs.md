# PushTranscriberJobs

**录音文件识别**
录音文件识别接口，用于识别长录音文件，录音文件放在华为云OBS（对象存储服务）上。

由于录音文件识别通常会需要较长的时间，因此识别是异步的，也即接口分为创建识别任务和查询任务状态两个接口。创建识别任务接口创建任务完成后返回，然后用户通过调用查询任务状态接口来获得转写状态和结果。

**功能介绍**
该接口用于提交录音文件识别任务，其中录音文件保存在用户的OBS桶中。用户开通录音识别服务时，需授权录音文件引擎读取用户OBS桶权限。

接口约束
录音时长不超过5小时，文件大小不超过300M，识别结果保存72小时（从识别完成的时间算起）。72小时后如果再访问，将会返回 "task id is not found"错误。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asr/transcriber/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。SIS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用SIS服务，账单归到企业ID对应的企业项目中。
    - 携带错误的ID，正常使用SIS服务，账单的企业项目会被分类为“default”。
    - 不携带ID，正常使用SIS服务，账单的企业项目会被分类为“default”。
  --config.property
    required    string    body    所使用的模型特征串。通常是“语种_采样率_领域”的形式，例如chinese_8k_common。
    
    采样率需要与音频采样率保持一致。
    
    当前支持如下模型特征串：
    
    chinese_8k_general （最新8k 通用版e2e模型，推荐使用）
    
    chinese_16k_media (音视频领域，区域仅支持cn-north-4，cn-east-3)
    
    chinese_8k_common
    
    chinese_16k_conversation
    
    chinese_8k_bank（银行领域，区域仅支持cn-north-4）
    
    chinese_8k_insurance（保险领域，区域仅支持cn-north-4）
    
    sichuan_8k_common （四川话识别，区域支持cn-north-4，cn-east-3）
  --data_url
    required    string    body    存放在OBS的音频文件路径。OBS的region要和请求服务的region保持一致，region不一致则OBS不可用，即使obs是公开访问权限。
  --config.add_punc
    optional    string    body    是否加标点， 可以为 yes, no(缺省)。
  --config.audio_format
    optional    string    body    支持语音的格式。
    
    audioformat取值范围:
    
    auto  自动判断，系统会自动判断并支持WAV（内部支持pcm/ulaw/alaw/adpcm编码格式）、MP3、M4A、ogg-speex、ogg-opus、AMR、wma等格式，相应的文件后缀名为.wav, .mp3, .m4a, .spx, .opus, .amr 和.wma, 不区分大小写。支持双声道的音频。
    
    pcm16k16bit  16k16bit裸音频录音数据。
    
    pcm8k16bit   8k16bit裸音频录音数据。
    
    ulaw16k8bit  16k8bit ulaw 裸音频录音数据。
    
    ulaw8k8bit   8k8bit ulaw 裸音频录音数据。
    
    alaw16k8bit  16k8bit alaw 裸音频录音数据。
    
    alaw8k8bit   8k8bit alaw 裸音频录音数据。
    
    vox8k4bit    8k4bit vox 裸音频录音数据。
    
    v3_8k4bit    8k4bit v3 裸音频录音数据。
  --config.callback_url
    optional    string    body    用于录音文件识表示回调 url，即用户用于接收识别结果的服务器地址，不支持IP地址方式调用，url长度小于2048字节。服务请求方法为POST。
    
    如果用户使用回调方式获取识别结果，需填写该参数，处理成功后用户服务器需返回状态码“200”。
    
    如果用户使用轮询方式获取识别结果，则无需填写该参数。别结果的回调url，不使用则不填写。
  --config.digit_norm
    optional    string    body    表示是否将语音中的数字识别为阿拉伯数字，取值为yes 、 no，缺省为yes。
  --config.need_analysis_info.channel
    optional    string    body    语音文件声道信息，可以为MONO（缺省), LEFT_AGENT, RIGHT_AGENT。
    
    如果channel 为MONO，那么原始文件需要为单声道文件。
    
    如果为双声道文件，系统会将其转换成单声道文件，可能会影响识别效果。
    
    如果 channel 为 LEFT_AGENT或RIGHT_AGENT, 则原始文件需要为双声道文件，如果为单声道文件，系统会将其转换成双声道文件，可能会影响识别效果。
    
    当channel 为 LEFT_AGENT或RIGHT_AGENT，且diarization为true时，系统会按照配置给出对应角色。其中：
    
    LEFT_AGENT 指定左声道语音为agent（坐席）,
    
    RIGHT_AGENT 指定右声道为agent（坐席）。
  --config.need_analysis_info.diarization
    optional    boolean    body    是否需要做话者分离。缺省为true，表示会进行话者分离，识别结果中会包含role项（角色）。如果diarization为false, 那么结果中不会出现role项。
  --config.need_analysis_info.emotion
    optional    boolean    body    是否需要做情绪检测, 缺省为true。
  --config.need_analysis_info.speed
    optional    boolean    body    是否需要输出语速信息, 缺省为true。
  --config.need_word_info
    optional    string    body    表示是否在识别结果中输出分词结果信息，取值为“yes”和“no”，默认为“no”。
  --config.vocabulary_id
    optional    string    body    热词表id，不使用则不填写。
```

## 请求示例

1. 执行 `hcloud SIS PushTranscriberJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS PushTranscriberJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "add_punc": "value",
      "audio_format": "value",
      "callback_url": "value",
      "digit_norm": "value",
      "need_analysis_info": {
        "channel": "value",
        "diarization": true,
        "emotion": true,
        "speed": true
      },
      "need_word_info": "value",
      "property": "value",
      "vocabulary_id": "value"
    },
    "data_url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS PushTranscriberJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建的任务标识, 如果创建任务成功时必须存在。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "567e6536-a89c-13c3-a882-826321939656"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.xxxx",
  "error_msg": "***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
