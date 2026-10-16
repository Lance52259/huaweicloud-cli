# CreateReportCustomEvent

支持租户将自开发的监控系统按照标准化集成至COC，集成后告警会按照标准格式上报至COC告警中心

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/event/huawei/custom/{{integration_key}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --integration_key
    required    string    path    集成ID
  --alarmDesc
    required    string    body    告警描述
  --alarmId
    required    string    body    告警id
  --alarmLevel
    required    string    body    告警级别。取值为Critical（紧急）, Major（重要）, Minor（次要）, Info（提示）
  --alarmName
    required    string    body    告警名称
  --alarmSource
    required    string    body    告警源
  --nameSpace
    required    string    body    告警发生时间
  --time
    required    integer    body    告警发生时间
  --URL
    optional    string    body    原始告警URL
  --additional
    optional    object    body    告警附加信息
  --alarmStatus
    optional    string    body    告警状态。一般取值为alarm（告警中）和ok（已恢复）
  --applicationId
    optional    string    body    应用id
  --regionId
    optional    string    body    告警发生区域
  --resourceId
    optional    string    body    资源ID
  --resourceName
    optional    string    body    资源名称
```

## 请求示例

1. 执行 `hcloud COC CreateReportCustomEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateReportCustomEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "URL": "value",
    "additional": "value",
    "alarmDesc": "value",
    "alarmId": "value",
    "alarmLevel": "value",
    "alarmName": "value",
    "alarmSource": "value",
    "alarmStatus": "value",
    "applicationId": "value",
    "nameSpace": "value",
    "regionId": "value",
    "resourceId": "value",
    "resourceName": "value",
    "time": 1
  },
  "path": {
    "integration_key": "value"
  }
}
```

```bash
hcloud COC CreateReportCustomEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
