# ShowUpgradeTaskDetail

根据任务ID查询升级任务详情。
- 包括定时配置、执行策略、灰度配置、应用对象等完整信息

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud Workspace ShowUpgradeTaskDetail --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID
  project_id
    string    ID
  task_name
    string    任务名称
  task_type
    integer    任务类型：0-云桌面 1-应用服务器 2-镜像
  scheduled_type
    string    执行周期类型：FIXED_TIME-指定时间 DAY-按天 WEEK-按周 MONTH-按月
  timezone
    string    时区
  week_list
    string    周期按周时：取值1~7，英文逗号分隔，如1,2,7
  month_list
    string    周期按月时：取值1~12，英文逗号分隔
  date_list
    string    周期按月时：取值1~31及L(代表当月最后一天)
  day_interval
    integer    按天跳过天数
  scheduled_date
    string    周期指定时间时：表示指定的日期
  scheduled_time
    string    指定的执行时间点
  cron_expression
    string    Cron表达式
  last_execute_status
    string    最近执行状态：SUCCESS-成功 FAILED-失败 RUNNING-执行中 WAITING-等待
  last_execute_time
    string    最近执行时间
  next_execute_time
    string    下次执行时间
  is_enable
    integer    启用状态：0-未启用 1-启用
  is_force_execute
    integer    是否强制升级：0-否 1-是
  min_version
    string    低于此版本升级
  target_version
    string    升级目标版本
  expire_enable
    integer    过期时间开启：0-未开启 1-开启
  expire_time
    string    过期时间
  is_notify
    integer    是否通知：0-不通知 1-通知
  extra_params
    string    扩展参数（JSON格式）
  execute_strategy
    integer    执行策略：0-全量下发 1-灰度下发
  grayscale_rule
    integer    灰度规则：0-确定 1-随机（execute_strategy=1时使用）
  gray_object_ids
    string    灰度对象id列表
  random_first_batch_count
    integer    随机首批执行数
  gray_fail_threshold
    integer    首批执行失败阈值
  scheduled_end_time
    string    时间窗结束时间
  description
    string    任务描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cron_expression": "0 2 * * *",
  "date_list": "1,15,L",
  "day_interval": 1,
  "description": "每日凌晨2点执行桌面升级",
  "execute_strategy": 0,
  "expire_enable": 1,
  "expire_time": "2026-12-31 23:59:59",
  "extra_params": "{}",
  "gray_fail_threshold": 10,
  "gray_object_ids": "sid-001,sid-002,sid-003",
  "grayscale_rule": 0,
  "id": "task-001",
  "is_enable": 1,
  "is_force_execute": 1,
  "is_notify": 1,
  "last_execute_status": "SUCCESS",
  "last_execute_time": "2026-05-08T02:00:00Z",
  "min_version": "23.0.0",
  "month_list": "1,6,12",
  "next_execute_time": "2026-05-09T02:00:00Z",
  "project_id": "project-001",
  "random_first_batch_count": 100,
  "scheduled_date": "2026-05-01",
  "scheduled_end_time": "12:00:00",
  "scheduled_time": "02:00",
  "scheduled_type": "DAY",
  "target_version": "24.6.3",
  "task_name": "每日桌面升级任务",
  "task_type": 0,
  "timezone": "Asia/Shanghai",
  "week_list": "1,2,7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
