# ShowSubtitleFile

该接口用于查询分身数字人视频字幕文件任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/subtitle-files/{{job_id}}`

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
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowSubtitleFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowSubtitleFile --skeleton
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
hcloud MetaStudio ShowSubtitleFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_state
    string    字幕文件所有任务状态。
    * GENERATING：字幕文件任务生成中。
    * GENERATED：字幕文件生成结束。
  subtitle_file_info.[N].sequence_no
    integer    剧本序号。
  subtitle_file_info.[N].subtitle_file_state
    string    字幕文件生成状态。
    * GENERATING：字幕文件生成中。
    * GENERATE_SUCCEED：字幕文件生成成功。
    * GENERATE_FAILED：字幕文件生成失败。
  subtitle_file_info.[N].subtitle_file_download_url
    string    字幕文件下载链接。
  subtitle_file_info.[N].subtitle_file_upload_url
    string    字幕文件上传链接。
  subtitle_file_info.[N].generate_time
    string    字幕文件生成时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  subtitle_file_info.[N].error_info.error_code
    string    错误码。
  subtitle_file_info.[N].error_info.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subtitle_file_info": [
    {
      "subtitle_file_state": "GENERATE_SUCCEED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "MSS.00000002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
