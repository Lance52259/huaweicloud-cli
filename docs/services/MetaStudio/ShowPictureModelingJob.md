# ShowPictureModelingJob

该接口用于风格化查询照片建模任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/stylized/picture-modelings/{{job_id}}`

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

1. 执行 `hcloud MetaStudio ShowPictureModelingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowPictureModelingJob --skeleton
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
hcloud MetaStudio ShowPictureModelingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    照片建模任务ID。
  state
    string    任务的状态。
    * WAITING：等待任务调度
    * PROCESSING：正在处理
    * PARTIAL_SUCCEED：部分成功（模型生成，截图失败）
    * SUCCEED：成功
    * FAILED：失败
    * CANCELED：取消
  start_time
    string    任务开始时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  end_time
    string    任务结束时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
  model_asset_id
    string    模型资产ID。
  name
    string    数字人模型名称。
  style_id
    string    风格ID。
  model_cover_url
    string    模型封面URL。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2022-11-07T11:43:32Z",
  "job_id": "f503894a-20e2-4274-ad88-8364f59a93da_SMS",
  "model_asset_id": "3fcb602bdbe4982ff59832b172949a21",
  "model_cover_url": "https://digitalhuman.obs.cn-east-3.myhuaweicloud.com:443/0d697589d98091f12f92c0073501cd79/3fcb602bdbe4982ff59832b172949a21/656dffa9f8fa60cfc99701d4034fd8a4.png?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1668752064\u0026Signature=DXJ9rIuf0Sf4aDlR95icBU%2Bu9Y8%3D",
  "name": "my_model",
  "start_time": "2022-11-07T11:43:08Z",
  "state": "SUCCEED",
  "style_id": "system_male_001"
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
