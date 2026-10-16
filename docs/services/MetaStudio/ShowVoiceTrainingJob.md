# ShowVoiceTrainingJob

查询语音训练任务详情

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/jobs/{{job_id}}`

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

1. 执行 `hcloud MetaStudio ShowVoiceTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowVoiceTrainingJob --skeleton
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
hcloud MetaStudio ShowVoiceTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_type
    string    训练类型。
    * BASIC: 基础版(20句话)
    * MIDDLE: 进阶版(100句话)
    * ADVANCE: 高级版
    * THIRD_PARTY: 第三方出门问问训练版
    * THIRD_PARTY_LJZN: 第三方逻辑智能训练版
    * FLEXUS: Flexus版---用的是大模型特征提取
  job_id
    string    任务id。
  app_user_id
    string    用户id。
  voice_name
    string    音色名称。该名称会作为资产库中音色模型资产名称。
  sex
    string    性别。
    * FEMALE: 女性
    * MALE: 是男性
  language
    string    语言。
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
  reject_times
    integer    本次任务中该状态出现的次数
  asset_id
    string    当任务状态为成功时呈现,音色模型在资产库中的id。
  job_failed_code
    string    当任务失败时呈现,失败错误码。
  job_failed_reason
    string    当任务失败时呈现,失败原因。
  create_time
    integer    任务创建时间。
  lastupdate_time
    integer    任务状态更新时间。
  voice_authorization_url
    string    用户授权书连接。
  training_input_source_url
    string    用户原始输入数据url。
  create_type
    string    任务创建方式。
    * PACKAGE: 使用一个zip包包含所有数据
    * SEGMENT: 逐句上传数据
  tag
    string    任务标签。
    * ECOMMERCE: 电商
    * NEWS: 新闻
    * MARKETING: 营销
    * LIVE: 直播
    * EDUCATION: 教培
    * CUSTOMER: 客服
    * STORYTELLING: 故事
  phone
    string    手机号
  dhtms_job_id
    string    形象制作任务id
  batch_name
    string    批次名称
  allocated_resource.resource_id
    string    资源ID。
  allocated_resource.charge_mode
    string    资源计费类型。
    * ON_DEMAND:按需计费，目前只有进阶版声音，最多制作三个任务
    * PERIODIC: 包周期
    * ONE_TIME：一次性计费
    > * 一次性计费包括：租户订购的一次性资源，SP管理员分配给租户的一次性资源。
  allocated_resource.expire_time
    string    资源过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  output_language
    string    模型输出语言类型
  is_remake
    boolean    任务是否重做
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
  is_ondemand_resource
    boolean    是否是按需任务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_user_id": "123qwe",
  "asset_id": "my_asset_id",
  "create_time": 2147483647,
  "create_type": "PACKAGE",
  "job_failed_code": "MSS.00000000",
  "job_failed_reason": "error reason",
  "job_id": "abcdefg",
  "job_type": "BASIC",
  "language": "CN",
  "lastupdate_time": 2147483647,
  "sex": "FEMALE",
  "state": "WAITING",
  "tag": "ECOMMERCE",
  "voice_authorization_url": "https://bucket/data",
  "voice_name": "女声"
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
