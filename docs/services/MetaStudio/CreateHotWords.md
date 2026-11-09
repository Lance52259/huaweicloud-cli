# CreateHotWords

该接口用于创建热词记录。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/hot-words`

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
  --hot_words_type
    required    string    body    热词类型。
    > SIS:使用的语音识别服务为SIS时选此类型
    > MOBVOI:使用的语音识别服务为MOBVOI时选择此类型
  --robot_id
    required    string    body    应用ID。
  --mobvoi_hot_words.language
    optional    string    body    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  --mobvoi_hot_words.vocabulary_id
    optional    string    body    热词ID。
  --sis_hot_words.language
    optional    string    body    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  --sis_hot_words.region
    optional    integer    body    对接SIS服务的区域。
    > 0：北京四；3：上海一；
  --sis_hot_words.sis_project_id
    optional    string    body    SIS服务所在区域projectId
  --sis_hot_words.vocabulary_id
    optional    string    body    热词ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateHotWords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateHotWords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hot_words_type": "SIS",
    "mobvoi_hot_words": {
      "language": "zh_CN",
      "vocabulary_id": "036bd500-27cd-4e2d-bba9-0e6baf9c1bd8"
    },
    "robot_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
    "sis_hot_words": {
      "language": "zh_CN",
      "region": 0,
      "sis_project_id": "3c4a6bad10334e64823520d734d8f678",
      "vocabulary_id": "036bd500-27cd-4e2d-bba9-0e6baf9c1bd8"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateHotWords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hot_words_id
    string    热词记录ID。
  robot_id
    string    应用ID。
  hot_words_type
    string    热词类型。
    > SIS:使用的语音识别服务为SIS时选此类型
    > MOBVOI:使用的语音识别服务为MOBVOI时选择此类型
  vocabulary_id
    string    热词ID(sis中配置)。
  sis_project_id
    string    SIS服务所在区域projectId
  region
    integer    对接SIS服务的区域。
    > 0：北京四；3：上海一；
  language
    string    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2021-01-10T08:43:17Z",
  "hot_words_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
  "hot_words_type": "SIS",
  "language": "CN",
  "region": 0,
  "robot_id": "b3e2b1db10b34f45bff241b133142627",
  "sis_project_id": "3c4a6bad10334e64823520d734d8f678",
  "update_time": "2021-01-10T08:43:17Z",
  "vocabulary_id": "036bd500-27cd-4e2d-bba9-0e6baf9c1bd8"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
