# Update2dModelTrainingJob

该接口用于更新分身数字人模型训练任务。用于在自动审核或者人工审核不通过情况下，更新训练视频、身份证照片等。
> * 该接口只能在AUTO_VERIFY_FAILED或者MANUAL_VERIFY_FAILED状态下调用

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-human-training-manage/user/jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    optional    string    body    分身数字人训练任务创建者的手机号。
  --is_background_replacement
    optional    boolean    body    分身数字人是否需要背景替换。需要背景替换的分身数字人训练视频需要绿幕拍摄。
  --is_fast_flexus
    optional    boolean    body    是否极速版flexus
  --name
    optional    string    body    分身数字人模型名称。该名称会作为资产库中分身数字人模型资产名称。
  --samples_basic_info.[N].action_name_en
    optional    string    body    原子动作英文名称。
  --samples_basic_info.[N].action_name_zh
    optional    string    body    原子动作中文名称。
  --samples_basic_info.[N].action_tag
    optional    string    body    原子动作标签。
  --samples_basic_info.[N].catalog
    optional    string    body    原子动作标签。
  --samples_basic_info.[N].is_selected
    optional    boolean    body    是否选择此动作。
  --samples_basic_info.[N].recommended_value
    optional    integer    body    推荐等级。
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

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio Update2dModelTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio Update2dModelTrainingJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_video_multipart_count": 0,
    "audio_source_type": "VIDEO",
    "batch_name": "第一批",
    "command_message": "UPDATE_VIDEO",
    "contact": "13775652635",
    "is_background_replacement": true,
    "is_fast_flexus": true,
    "name": "华为云笙",
    "samples_basic_info": [
      {
        "action_name_en": "Raise lest hand",
        "action_name_zh": "伸左手",
        "action_tag": "Raise lest hand",
        "catalog": "Raise lest hand",
        "is_selected": true,
        "recommended_value": 0
      }
    ],
    "supported_service": [
      {}
    ],
    "tags": [
      {}
    ],
    "video_multipart_count": 0,
    "voice_properties": {
      "job_tag": "ECOMMERCE",
      "language": "CN",
      "sex": "FEMALE"
    }
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio Update2dModelTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "cover_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_cover?param1=XXX\u0026param2=YYY",
  "grant_file_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_grantFile_tmp?param1=XXX\u0026param2=YYY",
  "id_card_image1_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage1_tmp?param1=XXX\u0026param2=YYY",
  "id_card_image2_upload_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage2_tmp?param1=XXX\u0026param2=YYY",
  "job_id": "efc5300ecdba4ea48d1ff13a9d907bc0",
  "training_video_upload_url": [
    "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_trainingVideo?param1=XXX\u0026param2=YYY",
    "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_trainingVideo?param1=XXX\u0026param2=YYY"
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
