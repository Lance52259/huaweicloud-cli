# CreateLogin

create a login

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/code-generation/login`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ide_type
    required    string    body    ide_type
  --ide_version
    required    string    body    ide_version
  --plugin_version
    required    string    body    plugin_version
```

## 请求示例

```bash
hcloud CloudIDE CreateLogin --cli-profile=profileName --ide_type=value --ide_version=value --plugin_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  login_id
    integer    login_id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_id": "12"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
