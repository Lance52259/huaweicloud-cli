# ListJobInstances

查询作业实例列表

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/instances/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --instanceType
    optional    string    query    作业调度方式：
    - 0：正常调度
    - 2：手工调度
    - 5：补数据
    - 6：子作业调度
    - 7：单次调度
  --jobName
    optional    string    query    作业名称。如果要查询指定批处理作业的实例列表，jobName就是批处理作业名称；如果要查询实时作业下某个节点关联的子作业，jobName格式为[实时作业名称]_[节点名称]。
  --limit
    optional    integer    query    分页参数:每页限定数量
  --maxPlanTime
    optional    integer    query    返回作业实例开始运行时间小于maxPlanTime的作业实例，单位为毫秒ms，默认设置为此时的时间点，且开始时间和结束时间的查询范围不超过7天。
  --minPlanTime
    optional    integer    query    返回作业实例开始运行时间大于minPlanTime的作业实例，单位为毫秒ms，默认设置为查询当天0点。
  --offset
    optional    integer    query    分页参数：页数
  --preciseQuery
    optional    boolean    query    支持通过作业名进行精确查询。
  --status
    optional    string    query    实例运行状态：
    - waiting：等待运行
    - running：运行中
    - success：运行成功
    - forceSuccess：强制成功
    - ignoreSuccess：忽略失败
    - freeze：冻结
    - skip-by-depend：跳过
    - waiting-confirm：待确认执行
    - fail： 运行失败
    - running-exception：运行异常
    - pause： 暂停
    - manual-stop：取消
```

## 请求示例

1. 执行 `hcloud DGC ListJobInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ListJobInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instanceType": "value",
    "jobName": "value",
    "limit": 1,
    "maxPlanTime": 1,
    "minPlanTime": 1,
    "offset": 1,
    "preciseQuery": true,
    "status": "value"
  }
}
```

```bash
hcloud DGC ListJobInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    -
  instances.[N].jobName
    string    作业名称。如果要查询指定批处理作业的实例列表，jobName就是批处理作业名。如果要查询实时作业下某个节点关联的子作业，jobName格式为[实时作业名称]_[节点名称]。
  instances.[N].status
    string    实例运行状态：
    - waiting：等待运行
    - running：运行中
    - success：运行成功
    - forceSuccess：强制成功
    - ignoreSuccess：忽略失败
    - freeze：冻结
    - skip-by-depend：跳过
    - waiting-confirm：待确认执行
    - fail： 运行失败
    - running-exception：运行异常
    - pause： 暂停
    - manual-stop：取消
  instances.[N].planTime
    integer    作业实例计划执行时间
  instances.[N].startTime
    integer    作业实例实际执行开始时间
  instances.[N].endTime
    integer    作业实例实际执行结束时间
  instances.[N].executeTime
    integer    执行耗时，单位：毫秒
  instances.[N].submitTime
    integer    作业提交运行时间
  instances.[N].instanceId
    integer    作业实例ID
  instances.[N].jobId
    integer    作业ID
  instances.[N].jobInstanceName
    string    作业实例运行时日志记录的实例名称, 非作业定义的名称
  instances.[N].instanceType
    integer    作业实例类型
  instances.[N].version
    integer    作业版本号
  instances.[N].ignoreSuccess
    boolean    作业成功状态，是否忽略成功
  instances.[N].forceSuccess
    boolean    作业成功状态，是否强制成功
  instances.[N].errorMessage
    string    作业实例失败的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "endTime": 1551671598000,
      "executeTime": 20,
      "forceSuccess": false,
      "ignoreSuccess": false,
      "instanceId": 34765689,
      "instanceType": 0,
      "jobId": "868641,",
      "jobInstanceName": "job_batch",
      "jobName": "job_batch",
      "planTime": 1551671580000,
      "startTime": 1551671580000,
      "status": "success",
      "submitTime": 1550910278706,
      "version": 2
    },
    {
      "endTime": 1551671538000,
      "executeTime": 30,
      "forceSuccess": false,
      "ignoreSuccess": false,
      "instanceId": 347642345,
      "instanceType": 0,
      "jobId": "868641,",
      "jobInstanceName": "job_batch",
      "jobName": "job_batch",
      "planTime": 1551671520000,
      "startTime": 1551671521000,
      "status": "success",
      "submitTime": 1550910278706,
      "version": 2
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0100",
  "error_msg": "The job does not exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
