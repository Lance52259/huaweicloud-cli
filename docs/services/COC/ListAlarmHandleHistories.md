# ListAlarmHandleHistories

查询告警工单历史。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/alarm-mgmt/alarm/{{alarm_id}}/handle-histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarm_id
    required    string    path    告警id
  --limit
    required    integer    query    每页限制数量
  --offset
    required    integer    query    偏移量
```

## 请求示例

```bash
hcloud COC ListAlarmHandleHistories --cli-profile=profileName --alarm_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数量
  alarm_handle_histories.[N].work_order_id
    string    执行工单id
  alarm_handle_histories.[N].create_name
    string    创建人名
  alarm_handle_histories.[N].create_alias
    string    创建人名
  alarm_handle_histories.[N].task_type
    string    任务类型
  alarm_handle_histories.[N].start_time
    integer    开始时间
  alarm_handle_histories.[N].end_time
    integer    结束时间
  alarm_handle_histories.[N].duration
    integer    总耗时
  alarm_handle_histories.[N].status
    string    状态
  alarm_handle_histories.[N].associated_task_id
    string    脚本或作业id
  alarm_handle_histories.[N].associated_task_name
    string    脚本或作业id
  alarm_handle_histories.[N].sub_task_info.sub_task_type
    string    子任务类型
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_id
    string    作业、脚本的id
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_name
    string    作业、脚本的名称
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_type
    string    作业、脚本的分类：自定义、公共
  resolved_record.resolved_time
    integer    清除汇聚告警的时间
  resolved_record.create_name
    string    执行人
  resolved_record.remarks
    string    清除时填写的备注
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_handle_histories": [
    {
      "associated_task_id": "string",
      "associated_task_name": "string",
      "create_alias": "string",
      "create_name": "string",
      "duration": 0,
      "end_time": 0,
      "start_time": 0,
      "status": "string",
      "sub_task_info": {
        "sub_associated_task_id": "string",
        "sub_associated_task_name": "string",
        "sub_associated_task_type": "CUSTOMIZATION",
        "sub_task_type": "script"
      },
      "task_type": "string",
      "work_order_id": "string"
    }
  ],
  "count": 0,
  "resolved_record": {
    "create_name": "string",
    "remarks": "string",
    "resolved_time": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
