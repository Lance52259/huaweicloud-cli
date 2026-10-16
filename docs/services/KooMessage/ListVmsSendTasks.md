# ListVmsSendTasks

支持用户根据过滤条件查询智能信息基础版任务列表。包括：发送任务名称、智能信息基础版模板ID等。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-basic/send-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    query    智能信息基础版任务创建开始时间。 样例为：2019-10-12T07:20:50Z。
  --end_time
    optional    string    query    智能信息基础版任务创建结束时间。 样例为：2019-10-12T07:20:50Z。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --operator
    optional    string    query    操作员。
  --send_begin_time
    optional    string    query    智能信息基础版任务发送开始时间。 样例为：2019-10-12T07:20:50Z。
  --send_end_time
    optional    string    query    智能信息基础版任务发送结束时间。 样例为：2019-10-12T07:20:50Z。
  --task_id
    optional    string    query    智能信息基础版任务ID。
  --task_name
    optional    string    query    智能信息基础版任务名称。
  --task_status
    optional    string    query    发送状态类型。
    - submit_success：提交成功
    - submit_failed：提交失败
    - processing：发送中
    - sending_failed：发送失败
    - re_submit_success：重试提交成功
    - sending_complete：发送完成
    - re_submit_failed：重试提交成功
    - re_processing：重试进行中
    - re_sending_complete：重试发送完成
    - scheduled：定时任务
  --tpl_id
    optional    string    query    智能信息基础版模板ID。
  --tpl_name
    optional    string    query    智能信息基础版模板名称。
```

## 请求示例

1. 执行 `hcloud KooMessage ListVmsSendTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListVmsSendTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "operator": "value",
    "send_begin_time": "value",
    "send_end_time": "value",
    "task_id": "value",
    "task_name": "value",
    "task_status": "value",
    "tpl_id": "value",
    "tpl_name": "value"
  }
}
```

```bash
hcloud KooMessage ListVmsSendTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.aim_basic_send_tasks.[N].task_id
    string    智能信息基础版任务ID。
  data.aim_basic_send_tasks.[N].task_name
    string    智能信息基础版任务名称。
  data.aim_basic_send_tasks.[N].task_state
    string    智能信息基础版任务状态。
  data.aim_basic_send_tasks.[N].tpl_id
    string    智能信息基础版模板ID。
  data.aim_basic_send_tasks.[N].tpl_name
    string    智能信息基础版模板名称。
  data.aim_basic_send_tasks.[N].operator
    string    操作员。
  data.aim_basic_send_tasks.[N].create_time
    string    智能信息基础版任务创建时间。
  data.aim_basic_send_tasks.[N].send_time
    string    智能信息基础版任务发送时间。
  data.aim_basic_send_tasks.[N].total_count
    integer    需要发送的手机号码总数（有效号码总数）。
  data.aim_basic_send_tasks.[N].success_count
    integer    已经发送成功的手机号码总数。
  data.aim_basic_send_tasks.[N].failed_count
    integer    已经发送失败的手机号码总数。
  data.aim_basic_send_tasks.[N].timeout_count
    integer    已经发送超时失败的手机号码总数（72小时没接收到状态认定为超时失败）。
  data.aim_basic_send_tasks.[N].exdata
    string    扩展字段。
    
    > 预留字段。
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
