# ListScheduledTasks

根据指定条件查询定时任务列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/scheduled-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    任务创建结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100，不传默认为当前时间。
  --instance_id
    optional    string    query    实例ID，不传该值默认查所有符合条件的实例。
  --job_name
    optional    string    query    任务名称，默认为空。对应取值如下：
    "RESIZE_FLAVOR"：变更实例的CPU和内存规格
  --job_status
    optional    string    query    任务执行状态，默认为空。 取值：
    - 值为"Pending"，表示任务未执行。
    - 值为"Running"，表示任务正在执行。
    - 值为"Completed"，表示任务执行成功。
    - 值为"Failed"，表示任务执行失败。
    - 值为"Canceled"，表示任务取消执行。
  --limit
    optional    integer    query    查询记录数。不传该参数时，默认为10,取值范围1-100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。
  --start_time
    optional    string    query    任务创建起始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100，不传默认为当前时间前七天。
```

## 请求示例

1. 执行 `hcloud DDS ListScheduledTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListScheduledTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "job_name": "value",
    "job_status": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud DDS ListScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    记录数量
  schedules.[N].job_id
    string    任务ID。
  schedules.[N].job_name
    string    任务名称。对应取值如下：
    
     "RESIZE_FLAVOR"：变更实例的CPU和内存规格
  schedules.[N].job_status
    string    任务执行状态。 取值：
    
    值为"Running"，表示任务正在执行。
    
    值为"Completed"，表示任务执行成功。
    
    值为"Failed"，表示任务执行失败。
    
    值为"Pending"，表示任务未执行。
  schedules.[N].instance_id
    string    实例ID。
  schedules.[N].instance_name
    string    实例名称。
  schedules.[N].instance_status
    string    实例状态。 取值：
    
    值为“createfail”，表示实例创建失败。
    
    值为“creating”，表示实例创建中。
    
    值为“normal”，表示实例正常。
    
    值为“abnormal”，表示实例异常。
    
    值为“deleted”，表示实例已删除。
  schedules.[N].create_time
    string    任务创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  schedules.[N].start_time
    string    任务开始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  schedules.[N].end_time
    string    任务结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedules": [
    {
      "create_time": "2019-05-26T10:41:14+0000",
      "end_time": "2019-05-26T12:51:14+0000",
      "instance_id": "a2b33e2077ee41e397e57cd2f022b72fin02",
      "instance_name": "dds-zzx-recover",
      "instance_status": "normal",
      "job_id": "3861199d-c196-4791-bcd0-b45fde754f50",
      "job_name": "RESIZE_FLAVOR",
      "job_status": "Pending",
      "start_time": "2019-05-26T10:41:14+0000"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
