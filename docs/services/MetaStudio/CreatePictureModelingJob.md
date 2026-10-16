# CreatePictureModelingJob

该接口用于创建风格化照片建模任务。通过上传照片，生成风格化数字人模型。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human/stylized/picture-modelings`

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
  --file
    required    file    formData    照片文件。
    > 只能上传jpg/jpeg/png格式文件， 最大分辨率为3840*2160
  --name
    required    string    formData    数字人模型名称，首次创建时使用。
  --style_id
    required    string    formData    数字人风格ID。
    * system_male_001：男性风格01
    * system_female_001：女性风格01
    * system_male_002：男性风格02
    * system_female_002：女性风格02
  --notify_url
    optional    string    formData    照片建模任务结束的回调地址。
```

## 请求示例

1. 执行 `hcloud MetaStudio CreatePictureModelingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreatePictureModelingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "name": "value",
    "notify_url": "value",
    "style_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreatePictureModelingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  model_asset_id
    string    数字人资产ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "6eb78b2f-6ba2-4b59-bb07-d2fc372f8d39",
  "model_asset_id": "89026ecafff64514e3e4b225f228bc0d"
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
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
