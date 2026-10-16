# ListNosqlTaskList

根据指定条件查询定时任务列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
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
    	"REBOOT"：重启实例
    	"RESIZE_FLAVOR"：变更实例的CPU和内存规格
    	"UPGRADE_DATABASE"：补丁升级
  --job_status
    optional    string    query    任务执行状态，默认为空。 取值：
    	值为"Pending"，表示任务未执行。
    	值为"Running"，表示任务正在执行。
    	值为"Completed"，表示任务执行成功。
    	值为"Failed"，表示任务执行失败。
    	值为"Canceled"，表示任务取消执行。
  --limit
    optional    string    query    查询记录数。不传该参数时，默认为10,取值范围1-100。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。
  --start_time
    optional    string    query    任务创建起始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100，不传默认为当前时间前七天。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListNosqlTaskList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListNosqlTaskList --skeleton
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
    "limit": "value",
    "offset": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListNosqlTaskList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    string    记录总数。
  schedules.[N]
    array<string>    任务详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedules": [
    {
      "create_time": "2019-05-26T10:41:14+0000",
      "datastore_type": "GaussDB(for Cassandra)",
      "end_time": "2019-05-26T12:51:14+0000",
      "instance_id": "8a6117ece8a0457a90060441fa372e8ein06",
      "instance_name": "gauss-nosql",
      "instance_status": "normal",
      "job_id": "56d3c1138dcf4f1da73b0170700c78d0",
      "job_name": "REBOOT",
      "job_status": "Pending",
      "start_time": "2019-05-26T12:41:14+0000"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
