# Create2dModelTrainingJob

该接口用于创建分身数字人模型训练任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-training-manage/user/jobs`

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
  --name
    required    string    body    分身数字人模型名称。该名称会作为资产库中分身数字人模型资产名称。
  --action_video_multipart_count
    optional    integer    body    动作视频上传分片数。
  --audio_source_type
    optional    string    body    声音来源类型
    * VIDEO：视频中抽取音频
    * AUDIO：单独上传的音频
  --batch_name
    optional    string    body    分身数字人训练任务的批次名称。
  --command_message
    optional    string    body    命令类型：
    * UPDATE_VIDEO: 更新视频
    * UPLOAD_VIDEO：上传视频
    * CONFIRM_ACTION_VIDEO: 确认动作编排视频
    * GET_ACTION_VIDEO_MULTIPART: 获取动作编排视频分片
  --contact
    optional    string    body    分身数字人训练任务创建者的手机号
  --is_background_replacement
    optional    boolean    body    分身数字人是否需要背景替换。需要背景替换的分身数字人训练视频需要绿幕拍摄。
  --is_fast_flexus
    optional    boolean    body    是否极速版flexus
  --is_flexus
    optional    boolean    body    是否是基础版的形象训练
  --is_live_copy
    optional    boolean    body    是否是直播间复刻任务
  --is_ondemand_resource
    optional    boolean    body    分身数字人训练任务类型
    true 按需任务
    false 普通任务
  --is_only_human_model
    optional    boolean    body    是否只训练形象模型，不训练声音模型。仅Flexus版本时有效，默认false。
  --model_version
    optional    string    body    分身数字人模型版本。默认是V3.2版本模型。
    * V3.2：V3.2版本模型
    * V3.3: 极速版flexus训练用的模型
    > * V3和V2版本已废弃不用
  --supported_service.[N]
    optional    array<string>    body    该任务所生成的模型支持的业务类型，可多选。
    
    Flexus版数字人仅支持选择“VIDEO_2D”。
  --tags.[N]
    optional    array<string>    body    分身数字人训练任务标签。
  --video_multipart_count
    optional    integer    body    训练视频上传分片数（上传时对唯一训练视频文件的数据分片，用于对该文件的并发上传，不是分多个视频文件上传）。
  --voice_properties.job_tag
    optional    string    body    任务标签，为Flexus版声音的配置。
      * ECOMMERCE: 电商
      * NEWS: 新闻
      * MARKETING: 营销
  --voice_properties.language
    optional    string    body    训练语言，当前仅支持中文，为Flexus版声音的配置。
    * CN: 中文
    * EN: 英文
  --voice_properties.sex
    optional    string    body    语音性别，是男性声音还是女性声音，为Flexus版声音的配置。
    * FEMALE: 女性
    * MALE: 男性
```

## 请求示例

1. 执行 `hcloud MetaStudio Create2dModelTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio Create2dModelTrainingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_video_multipart_count": 1,
    "audio_source_type": "value",
    "batch_name": "value",
    "command_message": "value",
    "contact": "value",
    "is_background_replacement": true,
    "is_fast_flexus": true,
    "is_flexus": true,
    "is_live_copy": true,
    "is_ondemand_resource": true,
    "is_only_human_model": true,
    "model_version": "value",
    "name": "value",
    "supported_service": [
      {}
    ],
    "tags": [
      {}
    ],
    "video_multipart_count": 1,
    "voice_properties": {
      "job_tag": "value",
      "language": "value",
      "sex": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio Create2dModelTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  training_video_upload_url.[N]
    array<string>    分身数字人训练视频上传URL。该url在文件上传成功后失效，只能上传一次。注意：视频必须是1080p或者4K分辨率（横、竖屏皆可）的mp4格式，视频长度须大于等于3分钟且小于等于10分钟，否则审核会不通过。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  action_video_upload_url.[N]
    array<string>    分身数字人训练视频上传URL。该url在文件上传成功后失效，只能上传一次。注意：视频必须是1080p或者4K分辨率（横、竖屏皆可）的mp4格式，视频长度须大于等于3分钟且小于等于10分钟，否则审核会不通过。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  audio_upload_url
    string    音频数据训练上传URL。该url在文件上传成功后失效，只能上传一次
    > 通过该地址上传时，需设置content-type为application/zip。
  cover_upload_url
    string    模型封面上传URL。该URL在文件上传成功后失效，只能上传一次。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  id_card_image1_upload_url
    string    身份证正面照片上传URL。该URL在文件上传成功后失效，只能上传一次。注意：非NA用户必须上传，否则审核会不通过。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  id_card_image2_upload_url
    string    身份证反面照片上传URL。该URL在文件上传成功后失效，只能上传一次。注意：非NA用户必须上传，否则审核会不通过。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  grant_file_upload_url
    string    授权书上传URL。该URL在文件上传成功后失效，只能上传一次。注意：非NA用户必须上传，否则审核会不通过。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  pre_beauty_image_upload_url
    string    美白前图片上传url。
    > 通过该地址上传时，需设置content-type为application/octet-stream
  post_beauty_image_upload_url
    string    美白后图片上传url。
    > 通过该地址上传时，需设置content-type为application/octet-stream
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cover_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_cover?parma1=XXX\u0026param2=YYY",
  "grant_file_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_grantFile_tmp?parma1=XXX\u0026param2=YYY",
  "id_card_image1_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage1_tmp?parma1=XXX\u0026param2=YYY",
  "id_card_image2_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage2_tmp?parma1=XXX\u0026param2=YYY",
  "job_id": "efc5300ecdba4ea48d1ff13a9d907bc0",
  "training_video_upload_url": [
    "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_trainingVideo?parma1=XXX\u0026param2=YYY",
    "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_trainingVideo?parma1=XXX\u0026param2=YYY"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
