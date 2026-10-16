# StopApp

调用此接口停用单个应用。

应用停用后，新房间无法新增和加入，已加入的房间可以继续使用。合流、录制功能等也不可用。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`POST /v2/apps/{{app_id}}/disable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud CloudRTC StopApp/v2 --cli-profile=profileName --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    应用id
  state.state
    string    状态
    - ACTIVATION：开启
    - DEACTIVATION：停用
    - ARREARS：欠费
    - DELETED：已删除
  state.update_time
    string    app鉴权的更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "123456789abcdefghijklmno",
  "state": {
    "state": "DEACTIVATION",
    "update_time": "2020-07-26T07:03:05.075Z"
  }
}
```
### 错误响应示例（HTTP 404）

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
