# ListScheduleJobs

获取定时任务列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/scheduled-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --end_time
    optional    string    query    结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。 说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  --instance_id
    optional    string    query    实例ID，此参数是实例的唯一标识。
  --job_id
    optional    string    query    任务ID。
  --job_name
    optional    string    query    任务调度类型。
  --limit
    optional    string    query    查询记录数。默认为10
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为1，必须为数字，不能为负数。
  --start_time
    optional    string    query    起始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。 说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  --status
    optional    string    query    任务执行状态。
    取值：
    - 值为“Running”，表示任务正在执行。
    - 值为“Completed”，表示任务执行成功。
    - 值为“Failed”，表示任务执行失败。
    - 值为“Pending”，表示任务未执行。
```

## 请求示例

1. 执行 `hcloud GaussDB ListScheduleJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListScheduleJobs --skeleton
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
    "job_id": "value",
    "job_name": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GaussDB ListScheduleJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schedules.[N].job_id
    string    任务ID。
  schedules.[N].instance_id
    string    实例ID。
  schedules.[N].instance_name
    string    实例名称。
  schedules.[N].instance_status
    string    实例状态。
    取值：
    - 值为“createfail”，表示实例创建失败。
    - 值为“creating”，表示实例创建中。
    - 值为“normal”，表示实例正常。
    - 值为“abnormal”，表示实例异常。
    - 值为“deleted”，表示实例已删除。
  schedules.[N].project_id
    string    租户在某一region下的project ID。
  schedules.[N].job_name
    string    **参数解释**：
    任务名称。
    
    **取值范围**：
      - PROXY_VERSION_UPGRADE：表示数据库代理版本升级。
      - VERSION_UPGRADE：表示实例版本升级。
      - RESIZE_FLAVOR：表示实例规格变更。
      - REBOOT_NODE：表示重启节点。
      - REBOOT_INSTANCE：表示重启实例。
  schedules.[N].create_time
    string    任务创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。 说明：创建时返回值为空，数据库实例创建成功后该值不为空
  schedules.[N].start_time
    string    任务开始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。 说明：创建时返回值为空，数据库实例创建成功后该值不为空
  schedules.[N].end_time
    string    任务结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。 说明：创建时返回值为空，数据库实例创建成功后该值不为空
  schedules.[N].job_status
    string    任务执行状态。
    取值：
    - 值为“Pending”，表示延时任务，未执行。
    - 值为“Running”，表示任务正在执行。
    - 值为“Completed”，表示任务执行成功。
    - 值为“Failed”，表示任务执行失败。
  schedules.[N].datastore_type
    string    数据库类型。
  schedules.[N].target_config
    object    实例配置相关信息，比如规格等。
  schedules.[N].proxy_id
    string    **参数解释**：
    
    数据库代理ID，严格匹配UUID规则。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为po01，长度为36个字符。
  schedules.[N].proxy_name
    string    **参数解释**：
    
    数据库代理名称。
    
    **取值范围**：
    
    不涉及。
  total_count
    integer    记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedules": [
    {
      "create_time": "2018-08-06T10:41:14+0000",
      "datastore_type": "gaussdb-mysql",
      "end_time": "2018-08-06T10:41:14+0000",
      "instance_id": "79bc540dd4d6432784894a981fdfacfcin07",
      "instance_name": "gauss-f821",
      "instance_status": "BUILD",
      "job_id": "56d3c1138dcf4f1da73b0170700c78d0",
      "job_name": "VERSION_UPGRADE",
      "job_status": "Completed",
      "project_id": "053f533ead80d5102f0cc012e8d468a4",
      "proxy_id": "e87088f0b6a345e79db19d57c41fde15po01",
      "proxy_name": "proxy_name_1",
      "start_time": "2018-08-06T10:41:14+0000",
      "target_config": {
        "cpu": "2",
        "flavor": "gaussdb.mysql.xlarge.arm.4",
        "mem": "8"
      }
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
