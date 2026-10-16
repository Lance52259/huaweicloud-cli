# CollectTranscriberJob

该接口用于获取录音文件识别结果及识别状态。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asr/transcriber/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    录音文件识别任务标识符。
```

## 请求示例

```bash
hcloud SIS CollectTranscriberJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    录音文件识别任务标识符。
    
    使用“callback_url”回调url时，该字段会随结果发送至用户服务器。
    使用get接口查询，不会出现该字段
  status
    string    当前识别状态。具体状态如下所示：
    
    WAITING 等待识别。
    FINISHED 识别已经完成。
    ERROR 识别过程中发生错误。
  create_time
    string    任务创建时间, 遵循 RFC 3339格式。
    格式示例：2018-12-04T13:10:29.310Z。
  start_time
    string    开始识别时间, 遵循 RFC 3339格式。
    当status为FINISHED或ERROR时存在。
    格式示例：2018-12-04T13:10:29.310Z。
  finish_time
    string    识别完成时间, 遵循 RFC 3339格式。
    当status为FINISHED或ERROR时存在。
    格式示例：2018-12-04T13:10:29.310Z。
  segments.[N].start_time
    integer    一句的起始时间戳，单位ms。
  segments.[N].end_time
    integer    一句的结束时间戳，单位ms。
  segments.[N].result.text
    string    识别结果文本。
  segments.[N].result.analysis_info.role
    string    角色类型, 目前仅支持 AGENT(座席), USER(用户)。
  segments.[N].result.analysis_info.emotion
    string    情绪类型，目前支持NORMAL(正常)，ANGRY(愤怒)，UNKNOWN(未知)。
    在识别配置中emotion为true时存在。
  segments.[N].result.analysis_info.speed
    number    语速信息，单位是"每秒字数"。
    在识别配置中speed为true时存在。
  segments.[N].result.word_info.[N].start_time
    integer    起始时间
  segments.[N].result.word_info.[N].end_time
    integer    结束时间
  segments.[N].result.word_info.[N].word
    string    分词
  audio_duration
    integer    音频时长，单位ms
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2018-12-04T13:10:29.310Z",
  "status": "WAITING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
