# CreateShortJob

用户创建短任务（音频质量检测等），该接口会返回一个obs上传地址，用于上传语音文件。
文件上传后，调用“提交短任务”接口，启动短任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/voice-training-manage/user/short-jobs`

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
  --job_type
    required    string    body    短任务类型。
    * VOICE_ASSESS: 声音质量检测
  --language
    optional    string    body    语言。
    * CN: 中文
    * EN: 英文
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateShortJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateShortJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_type": "value",
    "language": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateShortJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
  data_uploading_url
    string    上传训练数据的地址。训练数据需打包成zip文件后，上传至该url。
    > 通过该obs地址上传时，需设置content-type为application/zip。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_uploading_url": "https://my-bucket/data.zip",
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
