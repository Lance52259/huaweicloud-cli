# RecognizeFlashAsr

极速版ASR(Restful API 接口, 适用于音频(文件大小<=100M,语音时长<=30分钟)文件的同步识别。
此接口以POST方式一次性上传整个音频或从华为OBS中下载音频， 识别结果将在请求响应中即刻返回，用于语音文件极速转写，质检分析的离线场景。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asr/flash`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --audio_format
    required    string    query    音频格式，audio_format取值范围：
    wav,mp3,m4a,aac,opus
  --obs_bucket_name
    required    string    query    obs桶名
  --obs_object_key
    required    string    query    obs对象key，经过urlencode编码，长度不超过1024个字符
  --property
    required    string    query    所使用的模型特征串。通常是 “语种_采样率_领域”的形式。
    采样率需要与音频采样率保持一致。
    当前支持如下模型特征串：
    chinese_8k_common
    chinese_16k_conversation
  --add_punc
    optional    string    query    是否加标点， 可以为 yes, 默认no
  --digit_norm
    optional    string    query    是否将音频中的数字使用阿拉伯数字的形式呈现，取值为yes，no，默认为yes
  --first_channel_only
    optional    string    query    表示是否在识别中只识别首个声道的音频数据，取值为“yes”和“no”，默认为“no”。
  --need_word_info
    optional    string    query    表示是否在识别结果中输出分词结果信息，取值为yes，no，默认no
  --vocabulary_id
    optional    string    query    热词表id
```

## 请求示例

1. 执行 `hcloud SIS RecognizeFlashAsr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS RecognizeFlashAsr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "add_punc": "value",
    "audio_format": "value",
    "digit_norm": "value",
    "first_channel_only": "value",
    "need_word_info": "value",
    "obs_bucket_name": "value",
    "obs_object_key": "value",
    "property": "value",
    "vocabulary_id": "value"
  }
}
```

```bash
hcloud SIS RecognizeFlashAsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体调用流程
  audio_duration
    integer    音频时长
  flash_result.[N].channel_id
    integer    音频声道id
  flash_result.[N].sentences.[N].end_time
    integer    分句结果信息
  flash_result.[N].sentences.[N].result.text
    string    调用成功表示识别出的内容。
  flash_result.[N].sentences.[N].result.score
    number    调用成功表示识别出的置信度，取值范围：0~1。
  flash_result.[N].sentences.[N].result.word_info.[N].start_time
    integer    起始时间
  flash_result.[N].sentences.[N].result.word_info.[N].end_time
    integer    结束时间
  flash_result.[N].sentences.[N].result.word_info.[N].word
    string    分词
  flash_result.[N].sentences.[N].start_time
    integer    一句话开始时间，单位毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audio_duration": 1310,
  "flash_result": [
    {
      "channel_id": 0,
      "sentences": [
        {
          "end_time": 1320,
          "result": {
            "score": 0.831,
            "text": "北京你好",
            "word_info": [
              {
                "end_time": 890,
                "start_time": 560,
                "word": "北京"
              },
              {
                "end_time": 1310,
                "start_time": 920,
                "word": "你好"
              }
            ]
          },
          "start_time": 560
        }
      ]
    }
  ],
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.0032",
  "error_msg": "property is invalid"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
