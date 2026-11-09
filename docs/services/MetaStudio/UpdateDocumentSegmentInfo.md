# UpdateDocumentSegmentInfo

该接口用于文档分段内容。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/document-segment/update`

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
  --document_id
    required    string    body    文档ID。
  --id
    required    string    body    文档分段文本ID。
  --text
    optional    string    body    文档分段文本。
  --text_index
    optional    integer    body    分段序号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio UpdateDocumentSegmentInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateDocumentSegmentInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "document_id": "2c9081c5953a998201953be9db160020",
    "id": "8a2de18a9559f1ce019559f26583002f",
    "text": "杭州历史文化内涵博大精深。",
    "text_index": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio UpdateDocumentSegmentInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
