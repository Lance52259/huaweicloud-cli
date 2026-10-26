# CheckProjectNameV4

检查项目名称是否存在

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/check-name`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_name
    required    string    body    项目名
```

## 请求示例

```bash
hcloud ProjectMan CheckProjectNameV4 --cli-profile=profileName --project_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exist
    boolean    是否存在相同的项目名称 true 存在， false 不存在
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"exist\": true\n}"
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
