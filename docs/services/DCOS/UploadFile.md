# UploadFile

上传附件

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/files/upload-file`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --file
    required    file    formData    文件,用户上传的服务单附件
  --file_name
    required    string    formData    文件名称,用户上传服务单附件的文件名
  --scene_code
    required    string    formData    文件上传场景,如服务单附件上传:order
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCOS UploadFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS UploadFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file",
    "file_name": "value",
    "scene_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCOS UploadFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_name
    string    用户上传附件名称
  file_id
    string    用户上传附件唯一id
  file_type
    string    文件类型
  size
    integer    用户上传附件大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "string",
  "file_name": "string",
  "file_type": "string",
  "size": 0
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
