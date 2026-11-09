# UpdateTestReportCustomDetailByUri

修改测试报告自定义模块

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v4/{{project_id}}/versions/{{version_uri}}/test-reports/{{report_uri}}/custom-infos/{{custom_info_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --custom_info_uri
    required    string    path    测试报告自定义模块Uri
  --report_uri
    required    string    path    测试报告Uri
  --version_uri
    required    string    path    计划uri
  --attachments.[N].doc_id
    optional    string    body    文档id
  --attachments.[N].file_name
    optional    string    body    文件名
  --attachments.[N].file_path
    optional    string    body    文件路径
  --attachments.[N].file_size
    optional    integer    body    文件大小
  --attachments.[N].file_type
    optional    string    body    文件类型
  --attachments.[N].related_type
    optional    string    body    附件类型 0 本地上传  other 关联文档
  --attachments.[N].store_file_name
    optional    string    body    保存文件名
  --description
    optional    string    body    描述
  --name
    optional    string    body    测试报告自定义模块名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTestReportCustomDetailByUri --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTestReportCustomDetailByUri --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachments": [
      {
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "文件名.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": 592424,
        "file_type": "txt",
        "related_type": "0",
        "store_file_name": "1626680359242499375.txt"
      }
    ],
    "description": "描述",
    "name": "测试报告自定义模块名称"
  },
  "path": {
    "custom_info_uri": "value",
    "project_id": "value",
    "report_uri": "value",
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTestReportCustomDetailByUri --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
