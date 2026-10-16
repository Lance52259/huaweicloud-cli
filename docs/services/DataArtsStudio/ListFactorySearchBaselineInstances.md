# ListFactorySearchBaselineInstances

查询基线实例列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/baselineinstance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --workspace_id
    required    string    query    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --baseline_name
    optional    string    query    基线任务名称。
  --end_time
    optional    integer    query    终止时间戳，用于检索基线任务实例的承诺时间，单位毫秒。默认为当天23点59分59秒，当start_time有值时，该值不能为空，最大查询范围为180天。
  --finish_status
    optional    string    query    完成状态：UNFINISH未完成，FINISH完成，默认查询所有状态。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。范围[1,100]
    默认值：10
  --offset
    optional    integer    query    分页列表的页数，默认值为1。取值范围大于等于1。
  --order_by
    optional    string    query    排序规则，示例 start_time_ms asc，表示按照开始时间升序排序，有如下取值：
    - start_time_ms asc：按照开始时间升序。
    - start_time_ms desc：按照开始时间降序。
    - end_time_ms asc：按照结束时间升序。
    - end_time_ms desc：按照结束时间降序。
    默认不排序。
  --owner_name
    optional    string    query    责任人。
  --priority
    optional    integer    query    优先级，取值有1/2/3/4/5，默认查询所有优先级。当同时查询优先级为1/2/3时，样例如下：priority=1&priority=2&priority=3
  --start_time
    optional    integer    query    开始时间戳，用于检索基线任务实例的承诺时间，单位毫秒。默认为当天0点0分0秒，当end_time有值时，该值不能为空。
  --status
    optional    string    query    状态：
    - ERROR：异常
    - SAFE：安全
    - DANGEROUS：预警
    - OVER：破线
    默认查询所有状态。
  --type
    optional    string    query    基线类型，DAY天基线，HOUR小时基线，默认查询所有基线类型。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactorySearchBaselineInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactorySearchBaselineInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "baseline_name": "value",
    "end_time": 1,
    "finish_status": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "priority": 1,
    "start_time": 1,
    "status": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactorySearchBaselineInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    基线实例总数。
  baseline_instances.[N].id
    string    基线实例ID。
  baseline_instances.[N].baseline
    object    基线明细。
  baseline_instances.[N].baseline_id
    string    基线ID。
  baseline_instances.[N].baseline_name
    string    基线任务名称。
  baseline_instances.[N].baseline_version
    integer    版本号。
  baseline_instances.[N].priority
    integer    优先级。
  baseline_instances.[N].dag
    string    基线任务实例作业依赖图（包含JOB_ID+JOB名称+版本号+是否为关键路径节点）。
  baseline_instances.[N].status
    string    基线实例状态。
  baseline_instances.[N].buffer
    integer    基线实例余量，单位为s。
  baseline_instances.[N].estimate_complete_time
    integer    预计完成时间戳，单位毫秒。
  baseline_instances.[N].expect_time
    integer    实例预警时间戳，单位毫秒。
  baseline_instances.[N].finish_status
    string    基线实例是否完成。
  baseline_instances.[N].start_time
    integer    基线实例开始时间戳，单位毫秒。
  baseline_instances.[N].end_time
    integer    基线实例结束时间戳，单位毫秒，finish_status（基线实例完成状态）为FINISH（已完成）时，返回基线实例的完成时间戳。
  baseline_instances.[N].execute_time
    integer    运行时间戳，单位毫秒。
  baseline_instances.[N].error_code
    string    错误编码。
  baseline_instances.[N].error_message
    string    错误信息。
  baseline_instances.[N].task_instances
    object    任务实例信息。
  baseline_instances.[N].owner_id
    string    责任人用户ID。
  baseline_instances.[N].owner_name
    string    责任人用户名称。
  baseline_instances.[N].domain_id
    string    责任人租户ID。
  baseline_instances.[N].domain_name
    string    责任人租户名称。
  baseline_instances.[N].project_id
    string    项目ID。
  baseline_instances.[N].instance_id
    string    DataArts Studio实例ID。
  baseline_instances.[N].workspace_id
    string    工作空间ID。
  baseline_instances.[N].first_alarm_time
    integer    首次告警时间戳，单位毫秒。
  baseline_instances.[N].last_alarm_time
    integer    最后告警时间戳，单位毫秒。
  baseline_instances.[N].sla_time
    integer    实例承诺时间戳，单位毫秒。
  baseline_instances.[N].process_time
    integer    处理时间戳，单位毫秒。
  baseline_instances.[N].recover_time
    integer    恢复时间戳，单位毫秒。
  baseline_instances.[N].ignore_time
    integer    忽略时间戳，单位毫秒。
  baseline_instances.[N].process_buffer
    integer    处理时长，设置处理时间所需要的时间，设置后在该时间段内将暂停事件报警，事件的处理操作记录会被记录。
  baseline_instances.[N].create_day
    integer    创建时间的天数，表示一年的第几天。
  baseline_instances.[N].instance_type
    string    实例类型。
  baseline_instances.[N].process_user_id
    string    基线处理人用户ID。
  baseline_instances.[N].process_user_name
    string    基线处理人用户名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "baseline_instances": [
    {
      "baseline": null,
      "baseline_id": "5888778043559265437",
      "baseline_name": "44",
      "baseline_version": 1,
      "buffer": 3600000,
      "create_day": 18,
      "dag": null,
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "domain_name": "test_user2",
      "end_time": null,
      "error_code": null,
      "error_message": null,
      "estimate_complete_time": 1737178200533,
      "execute_time": null,
      "expect_time": 1737178200533,
      "finish_status": "UNFINISH",
      "first_alarm_time": 1737181800168,
      "id": "1036839684825106585",
      "ignore_time": null,
      "instance_id": "65212faf-91e2-4914-a116-be71b1aaf49e",
      "instance_type": "HOUR",
      "last_alarm_time": 1737181800168,
      "owner_id": "7b71e498e75d44048c9a22dd3c54f978",
      "owner_name": "test_user1",
      "priority": 3,
      "process_buffer": null,
      "process_time": null,
      "process_user_id": null,
      "process_user_name": null,
      "project_id": "62099355b894428e8916573ae635f1f9",
      "recover_time": null,
      "sla_time": 1737181800533,
      "start_time": null,
      "status": "ERROR",
      "task_instances": null,
      "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
