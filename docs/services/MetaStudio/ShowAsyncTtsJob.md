# ShowAsyncTtsJob

该接口用于获取TTS音频文件下载链接。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ttsc/async-jobs/{{job_id}}`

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
  --job_id
    required    string    path    任务ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowAsyncTtsJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowAsyncTtsJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowAsyncTtsJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    string    音频文件是否已生成完成。该标记为PROCESSING时，应该每隔3秒再次调用本接口获取音频文件(WAITING 等待中,PROCESSING 处理中,SUCCEED 成功,FAILED 失败)。当存在该字段时，会返回以下文件的下载链接。
  code
    string    返回码。
  message
    string    异常信息。
  audio_file_url
    string    音频文件下载链接，有效期为1个小时。
  audio_info_file_url
    string    音频信息文件下载链接，有效期为1个小时。
  audio_srt_file_url
    string    字幕文件下载链接，有效期为1个小时。
  audio_action_file_url
    string    动作信息文件下载链接，有效期为1个小时。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audio_file_url": "https://xxx",
  "state": "SUCCEED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
