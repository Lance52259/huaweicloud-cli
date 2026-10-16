# ShowLockBlockingStatistics

查询锁阻塞数量统计。
仅支持SQLServer实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
  --current_time
    required    integer    query    当前时间戳（Unix timestamp），单位：毫秒。
```

## 请求示例

```bash
hcloud DAS ShowLockBlockingStatistics --cli-profile=profileName --project_id=value --instance_id=value --current_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_day_count
    integer    近1天锁阻塞总数
  last_week_count
    integer    近1周锁阻塞总数
  last_two_week_count
    integer    近2周锁阻塞总数
  last_month_count
    integer    近1月锁阻塞总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "last_day_count": 4,
  "last_month_count": 4,
  "last_two_week_count": 4,
  "last_week_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
