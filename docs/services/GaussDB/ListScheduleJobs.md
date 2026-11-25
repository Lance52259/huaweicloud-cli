# ListScheduleJobs

获取定时任务列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/scheduled-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListScheduleJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListScheduleJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListScheduleJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
