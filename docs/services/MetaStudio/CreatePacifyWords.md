# CreatePacifyWords

该接口用于创建安抚话术。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/pacify-words`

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
  --language
    required    string    body    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  --pacify_words
    required    string    body    安抚话术。
  --pacify_words_type
    required    integer    body    安抚话术类型
    > 0:通用安抚话术, 1:意图匹配安抚话术
  --robot_id
    required    string    body    应用ID。
  --intent
    optional    string    body    意图名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreatePacifyWords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreatePacifyWords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "intent": "SUGGESTION",
    "language": "zh_CN",
    "pacify_words": "这个问题我想想，请稍等",
    "pacify_words_type": 1,
    "robot_id": "39b9cedccec1f19b33d8f7ce1a6d35b9"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreatePacifyWords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pacify_words_id
    string    安抚话术ID。
  pacify_words
    string    安抚话术。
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
  robot_id
    string    应用ID。
  pacify_words_type
    integer    安抚话术类型
    > 0:通用安抚话术, 1:基于意图匹配安抚话术
  intent
    string    意图名称
  create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-09-01T06:34:21Z",
  "intent": "SUGGESTION",
  "language": "CN",
  "pacify_words": "这个问题我想想，请稍等",
  "pacify_words_id": "af482f19fa934279831844ddeb13eaab",
  "pacify_words_type": 1,
  "robot_id": "b3e2b1db10b34f45bff241b133142627",
  "update_time": "2023-09-01T06:34:21Z"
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
