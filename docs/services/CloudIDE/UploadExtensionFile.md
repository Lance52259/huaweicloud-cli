# UploadExtensionFile

上传插件

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/marketplace/file/plugin`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --official
    required    string    query    插件类型。目前只支持CodeArtsIDEOnline
  --file
    required    file    formData    文件
```

## 请求示例

1. 执行 `hcloud CloudIDE UploadExtensionFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE UploadExtensionFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CloudIDE UploadExtensionFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
