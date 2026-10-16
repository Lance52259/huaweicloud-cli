# UploadFile

上传附件

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/files/upload-file`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file
    required    file    formData    文件,用户上传的服务单附件
  --file_name
    required    string    formData    文件名称,用户上传服务单附件的文件名
  --scene_code
    required    string    formData    文件上传场景,如服务单附件上传:order
```

## 请求示例

1. 执行 `hcloud DCOS UploadFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS UploadFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "file_name": "value",
    "scene_code": "value"
  }
}
```

```bash
hcloud DCOS UploadFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
