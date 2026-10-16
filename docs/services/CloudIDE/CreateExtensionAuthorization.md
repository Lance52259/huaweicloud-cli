# CreateExtensionAuthorization

设置ide实例对插件的授权。同意、不同意、未知（下次重新询问）

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/extension/authorization/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CloudIDE CreateExtensionAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateExtensionAuthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extension_version": "value",
    "identifier": "value",
    "instance_id": "value",
    "status": "value"
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud CloudIDE CreateExtensionAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
