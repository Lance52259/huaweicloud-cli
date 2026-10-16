# ShowShortJob

查询短任务详情

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/short-jobs/{{job_id}}`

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
    required    string    path    任务id。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowShortJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowShortJob --skeleton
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
hcloud MetaStudio ShowShortJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_type
    string    短任务类型。
    * VOICE_ASSESS: 声音质量检测
  job_id
    string    任务id。
  state
    string    任务状态。
    * CREATING: 创建中
    * SYSTEM_AUDITING: 系统审核中
    * AUDITING: 人工审核中
    * WAITING_SPLIT: 等待切割
    * SPLITTING: 切割中
    * SPLIT_FAILED: 切割失败
    * ANNOTATING: 标注中
    * WAITING: 等待训练
    * PROCESSING: 任务训练中
    * RESULT_REVIEW: 审核结果
    * AUDIT_FAILED: 审核失败,等待用户重传数据
    * UPLOADING: 上传中
    * FAILED: 失败
    * SUCCEED: 成功
  job_failed_code
    string    当任务失败时呈现,失败错误码。
  job_failed_reason
    string    当任务失败时呈现,失败原因。
  create_time
    integer    任务创建时间。
  lastupdate_time
    integer    任务状态更新时间。
  assess_result.speed.expected
    string    预期信息
  assess_result.speed.actual
    string    实际信息
  assess_result.speed.suggestion
    string    中文建议
  assess_result.speed.suggestion_en
    string    英文建议
  assess_result.speed.status
    integer    是否超出范围
  assess_result.sound.expected
    string    预期信息
  assess_result.sound.actual
    string    实际信息
  assess_result.sound.suggestion
    string    中文建议
  assess_result.sound.suggestion_en
    string    英文建议
  assess_result.sound.status
    integer    是否超出范围
  assess_result.snr.expected
    string    预期信息
  assess_result.snr.actual
    string    实际信息
  assess_result.snr.suggestion
    string    中文建议
  assess_result.snr.suggestion_en
    string    英文建议
  assess_result.snr.status
    integer    是否超出范围
  assess_result.reverb.expected
    string    预期信息
  assess_result.reverb.actual
    string    实际信息
  assess_result.reverb.suggestion
    string    中文建议
  assess_result.reverb.suggestion_en
    string    英文建议
  assess_result.reverb.status
    integer    是否超出范围
  assess_result.dnsmos_ovrl.expected
    string    预期信息
  assess_result.dnsmos_ovrl.actual
    string    实际信息
  assess_result.dnsmos_ovrl.suggestion
    string    中文建议
  assess_result.dnsmos_ovrl.suggestion_en
    string    英文建议
  assess_result.dnsmos_ovrl.status
    integer    是否超出范围
  assess_result.dnsmos_bak.expected
    string    预期信息
  assess_result.dnsmos_bak.actual
    string    实际信息
  assess_result.dnsmos_bak.suggestion
    string    中文建议
  assess_result.dnsmos_bak.suggestion_en
    string    英文建议
  assess_result.dnsmos_bak.status
    integer    是否超出范围
  assess_result.suggestion
    string    综合建议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
