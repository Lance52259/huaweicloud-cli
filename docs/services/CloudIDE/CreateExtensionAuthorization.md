# CreateExtensionAuthorization

设置ide实例对插件的授权。同意、不同意、未知（下次重新询问）

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/extension/authorization/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    CodeArtsIDEOnline实例ID
  --extension_version
    required    string    body    插件版本
  --identifier
    required    string    body    插件标识(发布者.插件名)
  --status
    required    string    body    插件状态。
    - AGREE 同意
    - REJECT 不同意
    - UNKNOWN 未知（下次重新询问）
  --instance_id
    optional    string    body    CodeArtsIDEOnline实例ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateExtensionAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateExtensionAuthorization --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extension_version": "string",
    "identifier": "string",
    "instance_id": "string",
    "status": "AGREE"
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateExtensionAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true,
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IDE.00010129",
  "error_msg": "Instance does not belong to the user or tenant"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
