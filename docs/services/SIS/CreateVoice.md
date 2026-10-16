# CreateVoice

客户上传一段录音，并指定voice_name，在系统中注册声音。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vcs/voices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.voice_name
    required    string    body    注册声音的名称，不能以数字、下划线开头。仅包含大、小写英文字母、数字和下划线，且长度不超过20个字符。一个project id下的声音名称不能重复。
  --data
    required    string    body    录音数据，使用base64编码，大小不超过6MB。支持wav、mp3、m4a格式，采样率不小于16kHz，时长在5-25秒，支持单、双通道。
  --config.language
    optional    string    body    data中语音数据的语种，取值chinese、english。
    默认是chinese。
```

## 请求示例

```bash
hcloud SIS CreateVoice --cli-profile=profileName --project_id=value --config.voice_name=value --data=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体流程。
  result.voice_name
    string    注册声音的名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "voice_name": "chinese_xiaoming_xxxxxxxxxx"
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
