# ListScheduledTask

查询定时运维任务列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/schedule/task`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --approve_status
    optional    string    query    审批状态(PENDING,REJECTED,PASSED)
  --associated_task_type
    optional    string    query    任务类型(CUSTOMIZATION,COMMUNAL)
  --created_by
    optional    string    query    创建人
  --enterprise_project_id
    optional    string    query    企业项目id
  --last_execution_end_time
    optional    integer    query    最近执行时间的查询结束时间
  --last_execution_start_time
    optional    integer    query    最近执行时间的查询开始时间
  --last_execution_status
    optional    string    query    最近执行状态(READY,PROCESSING,ABNORMAL,FINISHED,PAUSED,CANCELED)
  --limit
    optional    integer    query    每页数量
  --marker
    optional    string    query    上一页数据的最后一条记录的id
  --offset
    optional    integer    query    分页指针
  --region_id
    optional    string    query    区域
  --resource_id
    optional    string    query    资源ID
  --reviewer
    optional    string    query    审批人ID
  --reviewer_user_name
    optional    string    query    审批人昵称
  --risk_level
    optional    string    query    风险等级
  --scheduled_type
    optional    string    query    定时类型(ONCE,PERIODIC,CRON)
  --task_id
    optional    string    query    任务ID
  --task_name
    optional    string    query    任务名称
  --task_type
    optional    string    query    引用任务类型(SCRIPT,RUNBOOK)
```

## 请求示例

1. 执行 `hcloud COC ListScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScheduledTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "approve_status": "value",
    "associated_task_type": "value",
    "created_by": "value",
    "enterprise_project_id": "value",
    "last_execution_end_time": 1,
    "last_execution_start_time": 1,
    "last_execution_status": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "region_id": "value",
    "resource_id": "value",
    "reviewer": "value",
    "reviewer_user_name": "value",
    "risk_level": "value",
    "scheduled_type": "value",
    "task_id": "value",
    "task_name": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud COC ListScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    定时运维总数量
  next_maker
    string    下次起始点
  scheduled_tasks.[N].id
    string    任务ID
  scheduled_tasks.[N].enterprise_project_id
    string    企业项目id
  scheduled_tasks.[N].name
    string    任务名称
  scheduled_tasks.[N].scheduled_type
    string    定时类型
  scheduled_tasks.[N].task_type
    string    引用任务类型
  scheduled_tasks.[N].associated_task_type
    string    关联的任务类型
  scheduled_tasks.[N].risk_level
    string    风险等级
  scheduled_tasks.[N].created_by
    string    创建人
  scheduled_tasks.[N].update_by
    string    修改人
  scheduled_tasks.[N].created_user_name
    string    创建人昵称
  scheduled_tasks.[N].reviewer
    string    审批人
  scheduled_tasks.[N].reviewer_user_name
    string    审批人昵称
  scheduled_tasks.[N].approve_status
    object    审批状态
  scheduled_tasks.[N].last_execution_time
    integer    最近执行时间时间戳
  scheduled_tasks.[N].last_execution_status
    string    最近执行状态
  scheduled_tasks.[N].execution_count
    integer    执行次数
  scheduled_tasks.[N].enabled
    boolean    是否启用
  scheduled_tasks.[N].created_time
    integer    创建时间
  scheduled_tasks.[N].modified_time
    integer    更新时间
  scheduled_tasks.[N].region_id
    string    区域
  scheduled_tasks.[N].associated_task_name
    string    脚本/作业名称
  scheduled_tasks.[N].associated_task_name_en
    string    脚本/作业名称(英文)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next_maker": "string",
  "scheduled_tasks": [
    {
      "approve_status": {},
      "associated_task_name": "string",
      "associated_task_name_en": "string",
      "associated_task_type": "string",
      "created_by": "string",
      "created_time": 0,
      "created_user_name": "string",
      "enabled": true,
      "enterprise_project_id": "string",
      "execution_count": 0,
      "id": "string",
      "last_execution_status": "string",
      "last_execution_time": 0,
      "modified_time": 0,
      "name": "string",
      "region_id": "string",
      "reviewer": "string",
      "reviewer_user_name": "string",
      "risk_level": "string",
      "scheduled_type": "string",
      "task_type": "string",
      "update_by": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
