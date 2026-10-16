# ShowDispatches

查询调度计划

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}/dispatches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud ROMA ShowDispatches --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dispatch_id
    string    调度计划ID
  task_id
    string    调度计划关联的任务ID
  start_datetime
    integer    调度计划的执行开始时间
  period
    string    调度计划执行周期的时间单位，当使用cron表达式时，为空
    - MIN (分钟)
    - HOUR (小时)
    - DAY (日)
    - WEEK (周)
    - MON (月)
  dispatch_interval
    integer    调度计划的执行间隔时间周期
  created_date
    integer    调度计划的创建时间
  last_modified_date
    integer    调度计划最近一次的修改时间
  remark
    string    调度计划的备注信息
  use_quartz_cron
    boolean    调度计划是否使用cron表达式，允许如下值：
    - true (使用cron表达式)
    - false (不使用cron表达式)
  cron
    string    调度计划的cron表达式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
