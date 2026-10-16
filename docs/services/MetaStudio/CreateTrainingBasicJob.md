# CreateTrainingBasicJob

用户创建语音训练基础版任务，该接口会返回一个obs上传地址，用于上传语音文件。

支持2种方式上传语音文件：
* 语音文件和文本文件打包成zip上传：语音文件已经切分成20个wav文件，每个语音文件对应一个txt文本文件，所有文件打包成zip文件。语音文件命名规则：0.wav~19.wav；文本文件命名规则：0.txt~19.txt。
* 语音文件和文本文件逐句上传：每次上传一句语料的语音文件和文本文件，再调用“确认在线录音结果”接口确认语音和文本内容是否一致。确认成功后再上传和确认下一句。

文件上传后，调用“提交语音训练任务”接口，启动审核和训练。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/voice-training-manage/user/basic-jobs`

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
  --voice_name
    required    string    body    音色名称。该名称会作为资产库中音色模型资产名称。
  --batch_name
    optional    string    body    批次名称
  --create_type
    optional    string    body    任务创建方式。
    * PACKAGE: 使用一个zip包包含所有数据
    * SEGMENT: 逐句上传数据
  --custom_text
    optional    string    body    自定义试听文本
  --description
    optional    string    body    一段描述信息,会呈现在资产库中。
  --dhtms_job_id
    optional    string    body    形象制作任务id
  --is_ondemand_resource
    optional    boolean    body    是否使用按需资源
  --language
    optional    string    body    训练语言,当前仅支持中文。
    * CN: 中文
    * EN: 英文
  --output_language
    optional    string    body    模型输出语言类型
  --phone
    optional    string    body    手机号
  --sex
    optional    string    body    语音性别,是男性声音还是女性声音。
    * FEMALE: 女性
    * MALE: 男性
  --supported_service.[N]
    optional    array<string>    body    支持的业务类型。：
    * VIDEO_2D：分身数字人视频制作
    * LIVE_2D：分身数字人直播
    * CHAT_2D：分身数字人智能交互
  --tag
    optional    string    body    任务标签。
    * ECOMMERCE: 电商
    * NEWS: 新闻
    * MARKETING: 营销
    * LIVE: 直播
    * EDUCATION: 教培
    * CUSTOMER: 客服
    * STORYTELLING: 故事
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateTrainingBasicJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateTrainingBasicJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "batch_name": "value",
    "create_type": "value",
    "custom_text": "value",
    "description": "value",
    "dhtms_job_id": "value",
    "is_ondemand_resource": true,
    "language": "value",
    "output_language": "value",
    "phone": "value",
    "sex": "value",
    "supported_service": [
      {}
    ],
    "tag": "value",
    "voice_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateTrainingBasicJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
  training_data_uploading_url
    string    上传训练数据的地址。训练数据需打包成zip文件后，上传至该url。
    
    create_type取值为package时设置。
    > 通过该obs地址上传时，需设置content-type为application/zip。
  segment_uploading_url.audio_uploading_url.[N]
    array<string>    音频上传的地址。
    
    通过该obs地址上传时，需设置content-type为audio/wav
  segment_uploading_url.txt_uploading_url.[N]
    array<string>    文本上传的地址。
    
    通过该obs地址上传时需设置content-type为text/plain
  authorization_letter_uploading_url
    string    授权书的上传地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorization_letter_uploading_url": "https://my-bucket/data",
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
  "segment_uploading_url": {
    "audio_uploading_url": [
      "https://my-bucket/data0.wav"
    ],
    "txt_uploading_url": [
      "https://my-bucket/data0.txt"
    ]
  },
  "training_data_uploading_url": "https://my-bucket/data.zip"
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
