# CreateReportCustomEvent

支持租户将自开发的监控系统按照标准化集成至COC，集成后告警会按照标准格式上报至COC告警中心

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/event/huawei/custom/{{integration_key}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateReportCustomEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateReportCustomEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "URL": "https://xxx.com",
    "additional": {},
    "alarmDesc": "string",
    "alarmId": "18cfxxxxxxxxxx0f8",
    "alarmLevel": "Critical",
    "alarmName": "Cpu 使用超额预警",
    "alarmSource": "coc",
    "alarmStatus": "alarm",
    "applicationId": "18cfa0a5ef8d",
    "nameSpace": "shanghai",
    "regionId": "cn-north-4",
    "resourceId": "18cxxxxxxxxxxxxff68625",
    "resourceName": "machine-1",
    "time": 1709118444540
  },
  "path": {
    "integration_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateReportCustomEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
