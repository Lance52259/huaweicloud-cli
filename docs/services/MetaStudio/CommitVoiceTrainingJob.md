# CommitVoiceTrainingJob

提交训练任务,执行该接口后,任务会进入审核状态,审核完成后会等待训练。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/voice-training-manage/user/jobs/{{job_id}}`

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
  --app_user_id
    optional    string    body    第三方用户id
  --custom_text
    optional    string    body    自定义试听文本
  --description
    optional    string    body    一段描述信息,会呈现在资产库中。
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
  --tag
    optional    string    body    任务标签。
    * ECOMMERCE: 电商
    * NEWS: 新闻
    * MARKETING: 营销
    * LIVE: 直播
    * EDUCATION: 教培
    * CUSTOMER: 客服
    * STORYTELLING: 故事
  --voice_name
    optional    string    body    音色名称。该名称会作为资产库中音色模型资产名称。
```

## 请求示例

1. 执行 `hcloud MetaStudio CommitVoiceTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CommitVoiceTrainingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_user_id": "value",
    "custom_text": "value",
    "description": "value",
    "language": "value",
    "output_language": "value",
    "phone": "value",
    "sex": "value",
    "tag": "value",
    "voice_name": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CommitVoiceTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
