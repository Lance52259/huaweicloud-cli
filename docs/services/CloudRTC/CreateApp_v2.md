# CreateApp

调用此接口创建应用。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`POST /v2/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_name
    required    string    body    app名称，仅支持填入utf8格式内容
```

## 请求示例

```bash
hcloud CloudRTC CreateApp/v2 --cli-profile=profileName --app_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  app_id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "60d539ba00d861ef0802742ce404400c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
