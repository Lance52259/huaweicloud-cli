# ShowDliAgency

获取dli委托信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DLI ShowDliAgency --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current_roles.[N]
    array<string>    当前已有委托
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  version
    string    版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_roles": [
    "ctable_adm",
    "vpc_netadm",
    "ief_adm",
    "dis_adm",
    "smn_adm",
    "obs_adm"
  ],
  "is_success": true,
  "message": "",
  "version": "v2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_cause": "审计日志的资源类型为job、template或cluster",
  "error_id": "CS.24002",
  "error_name": "AUDIT_LOG_RESOURCE_TYPE_ERROR",
  "error_suggestion": "请使用正确的资源类型",
  "error_time": 1574837373064
}
```
### 错误响应示例（HTTP 404）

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
