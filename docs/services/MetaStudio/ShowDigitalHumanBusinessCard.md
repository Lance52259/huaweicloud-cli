# ShowDigitalHumanBusinessCard

该接口用于查询数字人名片制作任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-business-cards/{{job_id}}`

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

1. 执行 `hcloud MetaStudio ShowDigitalHumanBusinessCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowDigitalHumanBusinessCard --skeleton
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
hcloud MetaStudio ShowDigitalHumanBusinessCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_info.job_id
    string    任务ID。
  job_info.state
    string    任务的状态。
    * WAITING: 等待
    * PROCESSING: 处理中
    * SUCCEED: 成功
    * FAILED: 失败
    * CANCELED: 取消
    * BLOCK: 冻结
  job_info.start_time
    string    数字人名片制作开始时间。
  job_info.end_time
    string    数字人名片制作结束时间。
  job_info.output_asset_config.asset_id
    string    输出视频资产ID。
  job_info.output_asset_config.asset_name
    string    输出视频资产名称。
  job_info.output_asset_config.cover_url
    string    视频封面URL。
  job_info.output_asset_config.preview_video_url
    string    预览视频下载URL。URL有效期24小时。
    > * 分身数字人视频制作不支持预览。
  job_info.error_info.error_code
    string    错误码。
  job_info.error_info.error_msg
    string    错误描述。
  job_info.create_time
    string    任务创建时间。
  job_info.lastupdate_time
    string    任务更新时间。
  job_info.business_card_type
    string    数字人名片类型。
    * 2D_DIGITAL_HUMAN_CARD：分身数字人名片
  card_templet_asset_id
    string    数字人名片模板资产ID，可以从资产库中查询。
  card_text_config.name
    string    姓名。
  card_text_config.company
    string    企业或组织名称。
  card_text_config.title
    string    职位名称。
  card_text_config.mobile_phone
    string    手机号码。
  card_text_config.phone
    string    固话号码。
  card_text_config.mail
    string    电子邮件地址。
  card_text_config.address
    string    地址。
  card_text_config.other1
    string    其他信息1。可填写一些公司广告语等
  card_text_config.other2
    string    其他信息2。可填写一些公司广告语等
  card_text_config.other3
    string    其他信息3。可填写一些公司广告语等
  card_image_url.human_image_url
    string    任务照片下载URL。
  card_image_url.logo_image
    string    Logo图片下载URL。
  introduction_type
    string    自我介绍驱动方式。
    * TEXT: 文本驱动，即通过TTS合成语音
    * AUDIO: 语音驱动，需要在资产库中先上传语音资产
  introduction_text
    string    自我介绍文本，用于驱动数字人口型。
  voice_asset_id
    string    音色资产ID，可以从资产库中查询。
  introduction_audio_asset_id
    string    自我介绍语音资产ID，用于驱动数字人口型。
    > * 介绍语音需要作为asset_type=AUDIO资产先上传至资产库。
    > * 使用时从资产库中查询。
  gender
    string    性别。
    * MALE：男性
    * FEMALE：女性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
