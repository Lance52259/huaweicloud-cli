# UpdateAutoRecord

更新自动录制配置，租户可以开启自动单流录制或者停用自动单流录制。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`PUT /v2/apps/{{app_id}}/auto-record-mode`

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
  --mode
    required    string    body    录制模式。
    - AUTO_RECORD_OFF：关闭自动录制。
    - AUTO_INDIVIDUAL_RECORD：开启单流自动录制，此时record_rule_id必须非空。
  --record_rule_id
    optional    string    body    录制规则id。
```

## 请求示例

1. 执行 `hcloud CloudRTC UpdateAutoRecord/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC UpdateAutoRecord/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "mode": "value",
    "record_rule_id": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud CloudRTC UpdateAutoRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    应用id
  auto_record_mode.mode
    string    录制模式。
    - AUTO_RECORD_OFF：关闭自动录制。
    - AUTO_INDIVIDUAL_RECORD：开启单流自动录制，此时record_rule_id必须非空。
  auto_record_mode.record_rule_id
    string    录制规则id。
  auto_record_mode.update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "123456789abcdefghijklmno",
  "auto_record_mode": {
    "mode": "AUTO_RECORD_OFF",
    "update_time": "2020-07-26T07:53:05.075Z"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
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
