# GenerateSpeech

用户指定一个声色名称，并指定对应的文本，合成对应的复刻的声音

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vcs/voices/clone`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.voice_name
    required    string    body    音色名称。
  --text
    required    string    body    待合成的文本，文本长度不大于300字符。
  --config.audio_format
    optional    string    body    语音格式头：wav、mp3、pcm。
    默认：wav
  --config.pitch
    optional    integer    body    音高：-500~500。
    默认：0
  --config.sample_rate
    optional    string    body    采样率：8kHz、16kHz、24kHz。
    默认：24kHz
  --config.speed
    optional    integer    body    语速：-500~500。
    默认：0
  --config.volume
    optional    integer    body    音量：0~100。
    默认：50
```

## 请求示例

1. 执行 `hcloud SIS GenerateSpeech --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS GenerateSpeech --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "audio_format": "value",
      "pitch": 1,
      "sample_rate": "value",
      "speed": 1,
      "voice_name": "value",
      "volume": 1
    },
    "text": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS GenerateSpeech --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体流程。
  result.data
    string    语音数据，Base64编码格式返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": "/+MgxAAUeHpMAUkQAANhuRAC..."
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SIS.0101",
  "error_msg": "auth failed, please check if token correct"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SIS.0100",
  "error_msg": "inner service exception"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
