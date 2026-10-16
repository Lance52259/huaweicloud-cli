# ListVoiceTrainingJob

查询语音训练任务列表

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --batch_name
    optional    string    query    批次名称。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --is_ondemand_resource
    optional    boolean    query    是否是按需任务
  --job_id
    optional    string    query    任务id。
  --job_type
    optional    string    query    训练类型。
    * BASIC: 基础版(20句话)
    * MIDDLE: 进阶版(100句话)
    * ADVANCE: 高级版
    * THIRD_PARTY: 第三方出门问问训练版
    * THIRD_PARTY_LJZN: 第三方逻辑智能训练版
    * FLEXUS: Flexus版---用的是大模型特征提取
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --sort_dir
    optional    string    query    排序规则：desc(降序)/asc(升序)
  --sort_key
    optional    string    query    排序字段，当前支持：ceate_time/update_time
  --state
    optional    string    query    任务状态，默认所有状态。
    可多个状态查询，使用英文逗号分隔。
    如state=FAILED,WAITING
    任务状态包括：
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
  --tag
    optional    string    query    任务标签。
  --update_since
    optional    string    query    过滤更新时间>=输入时间的记录。
  --update_until
    optional    string    query    过滤更新时间<=输入时间的记录。
  --voice_name
    optional    string    query    声音名称。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListVoiceTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListVoiceTrainingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "batch_name": "value",
    "create_since": "value",
    "create_until": "value",
    "is_ondemand_resource": true,
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value",
    "tag": "value",
    "update_since": "value",
    "update_until": "value",
    "voice_name": "value"
  }
}
```

```bash
hcloud MetaStudio ListVoiceTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足查询要求的任务总数。
  jobs.[N].job_type
    string    训练类型。
    * BASIC: 基础版(20句话)
    * MIDDLE: 进阶版(100句话)
    * ADVANCE: 高级版
    * THIRD_PARTY: 第三方出门问问训练版
    * THIRD_PARTY_LJZN: 第三方逻辑智能训练版
    * FLEXUS: Flexus版---用的是大模型特征提取
  jobs.[N].job_id
    string    任务id。
  jobs.[N].app_user_id
    string    用户id。
  jobs.[N].voice_name
    string    音色名称。该名称会作为资产库中音色模型资产名称。
  jobs.[N].sex
    string    性别。
    * FEMALE: 女性
    * MALE: 是男性
  jobs.[N].language
    string    语言。
  jobs.[N].state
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
  jobs.[N].reject_times
    integer    本次任务中该状态出现的次数
  jobs.[N].asset_id
    string    当任务状态为成功时呈现,音色模型在资产库中的id。
  jobs.[N].job_failed_code
    string    当任务失败时呈现,失败错误码。
  jobs.[N].job_failed_reason
    string    当任务失败时呈现,失败原因。
  jobs.[N].create_time
    integer    任务创建时间。
  jobs.[N].lastupdate_time
    integer    任务状态更新时间。
  jobs.[N].voice_authorization_url
    string    用户授权书连接。
  jobs.[N].training_input_source_url
    string    用户原始输入数据url。
  jobs.[N].create_type
    string    任务创建方式。
    * PACKAGE: 使用一个zip包包含所有数据
    * SEGMENT: 逐句上传数据
  jobs.[N].tag
    string    任务标签。
    * ECOMMERCE: 电商
    * NEWS: 新闻
    * MARKETING: 营销
    * LIVE: 直播
    * EDUCATION: 教培
    * CUSTOMER: 客服
    * STORYTELLING: 故事
  jobs.[N].phone
    string    手机号
  jobs.[N].dhtms_job_id
    string    形象制作任务id
  jobs.[N].batch_name
    string    批次名称
  jobs.[N].allocated_resource.resource_id
    string    资源ID。
  jobs.[N].allocated_resource.charge_mode
    string    资源计费类型。
    * ON_DEMAND:按需计费，目前只有进阶版声音，最多制作三个任务
    * PERIODIC: 包周期
    * ONE_TIME：一次性计费
    > * 一次性计费包括：租户订购的一次性资源，SP管理员分配给租户的一次性资源。
  jobs.[N].allocated_resource.expire_time
    string    资源过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  jobs.[N].output_language
    string    模型输出语言类型
  jobs.[N].is_remake
    boolean    任务是否重做
  jobs.[N].assess_result.speed.expected
    string    预期信息
  jobs.[N].assess_result.speed.actual
    string    实际信息
  jobs.[N].assess_result.speed.suggestion
    string    中文建议
  jobs.[N].assess_result.speed.suggestion_en
    string    英文建议
  jobs.[N].assess_result.speed.status
    integer    是否超出范围
  jobs.[N].assess_result.sound.expected
    string    预期信息
  jobs.[N].assess_result.sound.actual
    string    实际信息
  jobs.[N].assess_result.sound.suggestion
    string    中文建议
  jobs.[N].assess_result.sound.suggestion_en
    string    英文建议
  jobs.[N].assess_result.sound.status
    integer    是否超出范围
  jobs.[N].assess_result.snr.expected
    string    预期信息
  jobs.[N].assess_result.snr.actual
    string    实际信息
  jobs.[N].assess_result.snr.suggestion
    string    中文建议
  jobs.[N].assess_result.snr.suggestion_en
    string    英文建议
  jobs.[N].assess_result.snr.status
    integer    是否超出范围
  jobs.[N].assess_result.reverb.expected
    string    预期信息
  jobs.[N].assess_result.reverb.actual
    string    实际信息
  jobs.[N].assess_result.reverb.suggestion
    string    中文建议
  jobs.[N].assess_result.reverb.suggestion_en
    string    英文建议
  jobs.[N].assess_result.reverb.status
    integer    是否超出范围
  jobs.[N].assess_result.dnsmos_ovrl.expected
    string    预期信息
  jobs.[N].assess_result.dnsmos_ovrl.actual
    string    实际信息
  jobs.[N].assess_result.dnsmos_ovrl.suggestion
    string    中文建议
  jobs.[N].assess_result.dnsmos_ovrl.suggestion_en
    string    英文建议
  jobs.[N].assess_result.dnsmos_ovrl.status
    integer    是否超出范围
  jobs.[N].assess_result.dnsmos_bak.expected
    string    预期信息
  jobs.[N].assess_result.dnsmos_bak.actual
    string    实际信息
  jobs.[N].assess_result.dnsmos_bak.suggestion
    string    中文建议
  jobs.[N].assess_result.dnsmos_bak.suggestion_en
    string    英文建议
  jobs.[N].assess_result.dnsmos_bak.status
    integer    是否超出范围
  jobs.[N].assess_result.suggestion
    string    综合建议
  jobs.[N].is_ondemand_resource
    boolean    是否是按需任务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2147483647,
  "jobs": [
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
  ]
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
