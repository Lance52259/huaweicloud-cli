# CreateIntentAndQuestion

该接口用于创建知识库意图和问法。一个意图包含一个主题，一个答案，若干个问法等。接口使用限制详见[API使用限制](metastudio_02_0000.xml)。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/knowledge/intent-question`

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
  --answer
    required    string    body    问题答案。
  --name
    required    string    body    主题。
  --skill_id
    required    string    body    技能ID。
  --question_list.[N].question
    optional    string    body    问法。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateIntentAndQuestion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateIntentAndQuestion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "answer": "我是云笙",
    "name": "你是谁",
    "question_list": [
      {
        "question": "你叫什么名字"
      }
    ],
    "skill_id": "39b9cedccec1f19b33d8f7ce1a6d35b9"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateIntentAndQuestion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  intent_id
    string    意图ID。
  identify
    string    意图标识。
  question_list.[N].question_id
    string    问法ID。
  question_list.[N].question
    string    问法。
  question_list.[N].intent_id
    string    意图ID。
  question_list.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  question_list.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "identify": "INTENT_zc1Al8Uobwg2nMRvyXuFoVC69",
  "intent_id": "dce6e2196d02471b83ec48e31dea550c",
  "question_list": [
    {
      "question": "你叫什么名字"
    }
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
