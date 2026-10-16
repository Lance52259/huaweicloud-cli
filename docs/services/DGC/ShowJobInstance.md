# ShowJobInstance

查询作业实例详情

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_name}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --instance_id
    required    string    path    作业实例id.
  --job_name
    required    string    path    作业名称.
```

## 请求示例

```bash
hcloud DGC ShowJobInstance --cli-profile=profileName --project_id=value --instance_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobName
    string    作业名称
  instanceId
    integer    作业实例ID
  status
    string    作业实例状态：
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
  planTime
    integer    作业实例计划执行时间
  startTime
    integer    作业实例实际执行开始时间
  endTime
    integer    作业实例实际执行结束时间
  executeTime
    integer    执行耗时，单位：毫秒
  total
    integer    总的节点数据条数
  nodes.[N].nodeName
    string    节点名称
  nodes.[N].status
    string    节点状态：
    - waiting：等待运行
    - running：运行中
    - success：运行成功
    - fail： 运行失败
    - skip：跳过
    - pause： 暂停
    - manual-stop：取消
  nodes.[N].queue
    string    DLI资源队列名称。在返回响应中，仅DLI SQL或者DLI SPARK算子会返回DLI队列名称。
  nodes.[N].planTime
    integer    作业实例计划执行时间
  nodes.[N].startTime
    integer    节点实际执行开始时间
  nodes.[N].endTime
    integer    节点实际执行结束时间
  nodes.[N].type
    string    节点类型：
    - HiveSQL：执行Hive SQL脚本
    - SparkSQL：执行Spark SQL脚本
    - DWSSQL：执行DWS SQL脚本
    - DLISQL：执行DLI SQL脚本
    - Shell：执行Shell SQL脚本
    - CDMJob：执行CDM作业
    - DISTransferTask：创建DIS转储任务
    - CloudTableManager：CloudTable表管理，创建和删除表。
    - OBSManager：OBS路径管理，包括创建和删除路径。
    - RestClient：REST API请求
    - SMN：发送短信或邮件
    - MRSSpark：执行MRS服务的Spark作业
    - MapReduce：执行MRS服务的MapReduce作业
    - MRSFlinkJob：执行MRS服务的FlinkJob作业。
    - MRSHetuEngine：执行MRS服务的HetuEngine作业。
    - DLISpark：执行DLF服务的Spark作业
    - RDSSQL：传递SQL语句到RDS中执行。
    - ModelArts Train：执行ModelArts服务的workflow作业。
  nodes.[N].retryTimes
    integer    失败重试次数
  nodes.[N].instanceId
    integer    作业实例id
  nodes.[N].inputRowCount
    integer    写入数据行数
  nodes.[N].speed
    number    写入速度(行/秒)
  nodes.[N].logPath
    string    节点执行的日志路径
  instanceType
    integer    作业调度方式：
    - 0：正常调度
    - 2：手工调度
    - 5：补数据
    - 6：子作业调度
    - 7：单次调度
  forceSuccess
    boolean    作业实例状态筛选为强制成功，默认值：false
  ignoreSuccess
    boolean    作业实例状态筛选为忽略失败，默认值：false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
