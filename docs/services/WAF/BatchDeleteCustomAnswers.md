# BatchDeleteCustomAnswers

批量删除自定义代答库

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/custom-answers/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --answer_ids.[N]
    required    array<string>    body    代答库ID列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF BatchDeleteCustomAnswers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchDeleteCustomAnswers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "answer_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF BatchDeleteCustomAnswers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deleted.[N]
    array<string>    已删除的代答库ID列表
  failed.[N].answer_id
    string    代答库ID
  failed.[N].reason
    string    失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deleted": [
    "string"
  ],
  "failed": [
    {
      "answer_id": "string",
      "reason": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
