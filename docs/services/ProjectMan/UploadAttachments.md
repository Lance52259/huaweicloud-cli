# UploadAttachments

上传工作项附件

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/issues/{{issue_id}}/attachments/upload`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项id
  --attachment
    required    file    formData    附件文件， 最大上传大小为50M
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UploadAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UploadAttachments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "attachment": "path/to/file"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UploadAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    关联id
  issue_id
    integer    工作项id
  project_id
    string    项目id
  disk_filename
    string    云盘存贮名
  file_name
    string    文件名
  size
    string    文件大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_filename": "adfadsfasdfa.jpg",
  "file_name": "demo.jpg",
  "id": "1234,",
  "issue_id": "1232,",
  "project_id": "2c42a6d37ccc4197bf0b3dbe91be021a",
  "size": "1233"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
