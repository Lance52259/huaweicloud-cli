# ShowDeadLockStatistics

获取死锁统计

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --current_time
    required    integer    query    当前时间戳 ms
  --end_time
    required    integer    query    结束时间戳 ms
  --start_time
    required    integer    query    开始时间戳 ms
```

## 请求示例

1. 执行 `hcloud DAS ShowDeadLockStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowDeadLockStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "current_time": 1,
    "end_time": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ShowDeadLockStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_day_count
    integer    近1天死锁/锁阻塞总数
  last_week_count
    integer    近1周死锁/锁阻塞总数
  last_two_week_count
    integer    近2周死锁/锁阻塞总数
  last_month_count
    integer    近1月死锁/锁阻塞总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
