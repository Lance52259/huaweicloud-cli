# RecognizeShortAudio

一句话识别接口，用于短语音的同步识别。一次性上传整个音频，响应中即返回识别结果。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asr/short-audio`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.audio_format
    required    string    body    支持语音的格式。
    
    audio_format取值范围：
    
    pcm16k16bit  16k16bit单通道录音数据。
    
    pcm8k16bit   8k16bit单通道录音数据。
    
    ulaw16k8bit  16k8bit ulaw 单通道录音数据。
    
    ulaw8k8bit   8k8bit ulaw 单通道录音数据。
    
    alaw16k8bit  16k8bit alaw 单通道录音数据。
    
    alaw8k8bit   8k8bit alaw 单通道录音数据。
    
    mp3  mp3格式音频。目前仅支持单通道的音频。
    
    aac  aac格式音频。目前仅支持单通道的音频。
    
    wav  带wav封装头的格式，从封装头中自动确定格式，目前仅支持8k/16k采样率、单通道、pcm, alaw, ulaw三种编码格式
    
    amr  AMR窄带(8k) 压缩录音数据。
    
    amrwb  AMR 宽带(16k) 压缩录音数据。
    
    auto 由引擎自动判断音频数据的格式并解码，支持自动判断wav，mp3，amr/amrwb，aac，m4a，wma格式
  --config.property
    required    string    body    所使用的模型特征串。通常是 “语种_采样率_领域”的形式。
    
    采样率需要与音频采样率保持一致。
    
    当前支持如下模型特征串：
    
    chinese_16k_general  支持采样率为16k的中文普通话语音识别，同时可识别一些简单的方言。格式仅支持pcm16k16bit、mp3、wav，区域仅支持cn-north-4。
    
    chinese_16k_travel 支持采样率为16k的中文普通话语音识别，采用新一代端到端识别算法，并针对网约车质检场景进行了优化。格式仅支持pcm16k16bit、mp3、wav和aac，区域支持cn-east-3和cn-north-4（强烈推荐使用）。
    
    chinese_8k_common  支持采样率为8k的中文普通话语音识别。
    
    chinese_16k_common  支持采样率为16k的中文普通话语音识别。
    
    sichuan_16k_common  支持采样率为16k的中文普通话与四川话方言识别。区域仅支持cn-north-4。
    
    cantonese_16k_common  支持采样率为16k的粤语方言识别。区域仅支持cn-north-4。
    
    shanghai_16k_common  支持采样率为16k的上海话方言识别，区域仅支持cn-north-4。
    
    english_8k_common  支持采样率为16k的英文识别，区域仅支持cn-east-3，格式仅支持wav。
    
    english_16k_common  支持采样率为16k的英文识别，区域仅支持cn-east-3，格式仅支持wav。
  --data
    required    string    body    语音数据，base64编码，要求base64编码后大小不超过4M，音频时长不超过1分钟。
  --config.add_punc
    optional    string    body    表示是否在识别结果中添加标点，取值为“yes”和“no”，缺省为“no”。
  --config.auto_language_detect
    optional    string    body    表示是否开启普英方自动识别，取值为“yes”和“no”，默认为“no”。
  --config.digit_norm
    optional    string    body    表示是否将语音中的数字识别为阿拉伯数字，取值为“yes” 和 “no”，缺省为“yes”。
  --config.need_word_info
    optional    string    body    表示是否在识别结果中输出分词结果信息，取值为“yes”和“no”，默认为“no”。
  --config.vocabulary_id
    optional    string    body    热词表id，不使用则不填写。
```

## 请求示例

1. 执行 `hcloud SIS RecognizeShortAudio --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS RecognizeShortAudio --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "add_punc": "value",
      "audio_format": "value",
      "auto_language_detect": "value",
      "digit_norm": "value",
      "need_word_info": "value",
      "property": "value",
      "vocabulary_id": "value"
    },
    "data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS RecognizeShortAudio --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体流程，调用失败无此字段。
    
    在某些错误情况下可能没有此令牌字符串。
  result.text
    string    调用成功表示识别出的内容。
  result.score
    number    调用成功表示识别出的置信度，取值范围：0~1。
  result.word_info.[N].start_time
    integer    起始时间
  result.word_info.[N].end_time
    integer    结束时间
  result.word_info.[N].word
    string    分词
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "score": 0.9,
    "text": "欢迎使用语音云服务。",
    "word_info": [
      {
        "end_time": 570,
        "start_time": 150,
        "word": "欢迎"
      },
      {
        "end_time": 990,
        "start_time": 570,
        "word": "使用"
      },
      {
        "end_time": 1380,
        "start_time": 990,
        "word": "语音"
      },
      {
        "end_time": 1590,
        "start_time": 1380,
        "word": "云"
      },
      {
        "end_time": 2070,
        "start_time": 1590,
        "word": "服务"
      }
    ]
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.0001",
  "error_msg": "***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
