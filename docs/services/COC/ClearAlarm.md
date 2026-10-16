# ClearAlarm

批量清除告警。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/alarm-mgmt/alarms/cancel`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud COC ClearAlarm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ClearAlarm --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_ids": "value",
    "fault_recovery_time": 1,
    "is_service_interrupt": true,
    "remarks": "value",
    "start_time": 1
  }
}
```

```bash
hcloud COC ClearAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
