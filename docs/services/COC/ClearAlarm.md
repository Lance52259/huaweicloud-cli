# ClearAlarm

批量清除告警。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/alarm-mgmt/alarms/cancel`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --alarm_ids
    required    string    body    告警id拼接字符串，以”，“分隔
  --fault_recovery_time
    optional    integer    body    故障恢复时间
  --is_service_interrupt
    optional    boolean    body    业务是否中断
  --remarks
    optional    string    body    清除备注
  --start_time
    optional    integer    body    故障发生时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ClearAlarm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ClearAlarm --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_ids": "告警id拼接字符串，以”，“分隔",
    "fault_recovery_time": 0,
    "is_service_interrupt": true,
    "remarks": "清除备注",
    "start_time": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ClearAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    返回数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
