# UploadExtensionFile

上传插件

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/marketplace/file/plugin`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --official
    required    string    query    插件类型。目前只支持CodeArtsIDEOnline
  --file
    required    file    formData    文件
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE UploadExtensionFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE UploadExtensionFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "query": {
    "official": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE UploadExtensionFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.reason
    string    错误描述
  result
    object    结果
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "basicInformation": {
      "errors": [],
      "status": "success"
    },
    "file": {
      "errors": [],
      "status": "success"
    },
    "security": {
      "errors": [],
      "status": "success"
    },
    "upload": {
      "errors": [],
      "status": "success"
    }
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IDE.00000005",
  "error_msg": "suspended"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "IDE.00010001",
  "error_msg": "The user has not signed the service declare."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
