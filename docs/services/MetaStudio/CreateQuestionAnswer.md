# CreateQuestionAnswer

该接口用于创建问答对。一个问答对包含一个标准问题，一个答案，若干个相似问题等。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/question-answer`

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
  --knowledge_library_id
    required    string    body    知识库ID。
  --question
    required    string    body    标准问题。
  --similar_questions
    optional    string    body    所有相似问题，多个相似问题间用换行符\n分隔。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateQuestionAnswer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateQuestionAnswer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "answer": "我是智能助手",
    "knowledge_library_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
    "question": "你是谁",
    "similar_questions": "你是谁\\n你叫什么名字"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateQuestionAnswer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  question_answer_id
    string    问答对ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "question_answer_id": "dce6e2196d02471b83ec48e31dea550c"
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
