# ListJobs

查询作业列表清单

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --jobName
    optional    string    query    作业名称
  --jobType
    optional    string    query    作业类型:
     - REAL_TIME: 实时处理 
     - BATCH: 批处理
  --limit
    optional    integer    query    分页参数：每页限定数量
  --offset
    optional    integer    query    分页参数：页数
  --tags
    optional    string    query    作业标签
```

## 请求示例

1. 执行 `hcloud DGC ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "jobName": "value",
    "jobType": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value"
  }
}
```

```bash
hcloud DGC ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    作业数量
  jobs.[N].name
    string    作业名称
  jobs.[N].jobType
    string    作业类型
  jobs.[N].owner
    string    作业责任人，长度不能超过128个字符
  jobs.[N].priority
    integer    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级
  jobs.[N].status
    string    -
  jobs.[N].createUser
    string    作业的创建者
  jobs.[N].createTime
    integer    作业的创建时间
  jobs.[N].startTime
    integer    作业的启动时间
  jobs.[N].endTime
    integer    作业配置的结束时间
  jobs.[N].lastInstanceStatus
    string    作业最近一次运行实例状态，当jobType为BATCH时才有本字段
  jobs.[N].lastInstanceEndTime
    integer    作业最近一次运行实例运行结束时间，当jobType为BATCH时才有本字段
  jobs.[N].lastUpdateTime
    integer    作业最后一次更新时间
  jobs.[N].lastUpdateUser
    string    作业最后一次更新用户
  jobs.[N].path
    string    作业的路径
  jobs.[N].singleNodeJobFlag
    boolean    作业是否为单任务作业
  jobs.[N].flinkJobInfo
    string    flink作业信息
  jobs.[N].alarms.[N].alarmType
    string    告警类型
  jobs.[N].alarms.[N].topicUrn
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "createTime": 1684979659000,
      "createUser": "test_user",
      "jobType": "BATCH",
      "lastInstanceEndTime": 1687334412000,
      "lastInstanceStatus": "success",
      "lastUpdateTime": 1687265954000,
      "lastUpdateUser": "test_user_1",
      "name": "job_test",
      "owner": "test_user",
      "path": "/",
      "priority": 0,
      "singleNodeJobFlag": false,
      "startTime": 1687265922000,
      "status": "SCHEDULING"
    },
    {
      "createTime": 1684979659000,
      "createUser": "test_user_x",
      "jobType": "BATCH",
      "lastInstanceEndTime": 1687334412000,
      "lastInstanceStatus": "success",
      "lastUpdateTime": 1687265954000,
      "lastUpdateUser": "test_user_y",
      "name": "job_test_j",
      "owner": "test_user_y",
      "path": "/test/",
      "priority": 0,
      "singleNodeJobFlag": true,
      "startTime": 1687265932000,
      "status": "STOPPED"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
