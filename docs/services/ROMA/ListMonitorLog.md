# ListMonitorLog

查询单个任务的所有日志信息

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}/monitor-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_id
    required    string    path    任务ID
  --begin_time
    optional    integer    query    日志查询的起始时间，格式timestamp(ms)，使用UTC时区
  --end_time
    optional    integer    query    日志查询的结束时间，格式timestamp(ms)，使用UTC时区
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于1
```

## 请求示例

1. 执行 `hcloud ROMA ListMonitorLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListMonitorLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ROMA ListMonitorLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    当前页日志数量
  entities.[N].id
    string    单次任务执行的跟踪ID
  entities.[N].start_time
    integer    本次执行启动时间，格式timestamp(ms)，使用UTC时区
  entities.[N].dispatch_time
    integer    计划执行时间，格式timestamp(ms)，使用UTC时区
  entities.[N].end_time
    integer    写入结束时间，格式timestamp(ms)，使用UTC时区
  entities.[N].execute_status
    string    任务本次执行状态，允许如下值：UNSTARTED-未启动, WAITING-等待调度中, RUNNING-执行中, SUCCESS-执行成功, CANCELLED-任务取消, ERROR-执行异常
  entities.[N].position
    string    标识本次任务执行到哪一个阶段，允许如下值：ADAPTER-任务处于初始化阶段, READER-任务正在执行Reader读操作, WRITER-任务正在执行Writer写操作
  entities.[N].position_status
    string    任务本次执行当前阶段的状态，允许如下值：NORMAL-正在运行, NODE_END-本节点正常结束, RUNTIME_CANCEL-任务被取消, TASK_END-本任务正常结束, RUNTIME_ERR-运行时异常, INTERNAL_ERR-内部程序异常
  entities.[N].status
    integer    本次任务执行详细状态，使用状态码的形式</br> 状态码划分规则：reader端 100 ~ 499，writer端 500 ~ 899，其他900 ~ </br> 当前状态码如下：</br> 16-被强制取消</br> 99-任务开始</br> 100-Reader 任务开始</br> 101-Reader 任务结束</br> 102-正在读取数据</br> 103-读端数据源端异常</br> 104-读取数据结束</br> 105-读取数据为0</br> 106-读任务强制取消</br> 107-在reader plugin中，任务发生了中断</br> 108-读任务恢复运行</br> 500-Writer 任务开始</br> 501-Writer 任务结束</br> 502-正在数据写入</br> 503-目标端异常</br> 504-数据写入结束</br> 505-写任务强制取消</br> 506-在writer plugin中，任务发生了中断</br> 507-写任务恢复运行</br> 900-接收到调度请求</br> 901-任务运行结束</br> 902-任务已运行结束，正在进行数据完整性校验</br> 903-输出数据完整性校验结果</br> 904-经过数据完整性校验，发现有数据缺失，正在进行数据补偿</br> 905-输出数据补偿结果</br> 906-读取任务正在在排队中（平台资源）</br> 907-读取任务被拒绝执行，因为上一次调度还没有结束</br> 908-写入任务正在在排队中（平台资源）</br> 909-写入任务被拒绝执行，因为上一次调度还没有结束</br> 911-读取任务没有被正常开启，请检查网络是否通畅，参数是否正确</br> 912-写入任务没有被正常开启，请检查网络是否通畅，参数是否正确</br> 913-任务调度请求失败</br> 914-任务被拒绝执行，因为上一次调度还没有结束</br> 915-任务不正常运行</br> 916-任务日志上报异常</br>
  entities.[N].dirty_data_count
    integer    异常数据条数
  entities.[N].data_count
    integer    成功数据条数
  entities.[N].data_size
    number    成功数据大小，浮点数类型
  entities.[N].data_size_unit
    string    成功数据大小的计量单位
  entities.[N].spend_time
    integer    执行时长，单位：ms
  entities.[N].read_spend_time
    integer    读取执行时长，单位：ms，只有在定时任务时存在该属性
  entities.[N].write_spend_time
    integer    写入执行时长，单位：ms
  entities.[N].remarks
    string    本次执行结果简要信息
  entities.[N].detail_logs.[N].id
    string    任务每次执行步骤产生的唯一ID
  entities.[N].detail_logs.[N].status
    integer    当前步骤执行详细状态，使用状态码的形式</br> 状态码划分规则：reader端 100 ~ 499，writer端 500 ~ 899，其他900 ~ </br> 当前状态码如下：</br> 16-被强制取消</br> 99-任务开始</br> 100-Reader 任务开始</br> 101-Reader 任务结束</br> 102-正在读取数据</br> 103-读端数据源端异常</br> 104-读取数据结束</br> 105-读取数据为0</br> 106-读任务强制取消</br> 107-在reader plugin中，任务发生了中断</br> 108-读任务恢复运行</br> 500-Writer 任务开始</br> 501-Writer 任务结束</br> 502-正在数据写入</br> 503-目标端异常</br> 504-数据写入结束</br> 505-写任务强制取消</br> 506-在writer plugin中，任务发生了中断</br> 507-写任务恢复运行</br> 900-接收到调度请求</br> 901-任务运行结束</br> 902-任务已运行结束，正在进行数据完整性校验</br> 903-输出数据完整性校验结果</br> 904-经过数据完整性校验，发现有数据缺失，正在进行数据补偿</br> 905-输出数据补偿结果</br> 906-读取任务正在在排队中（平台资源）</br> 907-读取任务被拒绝执行，因为上一次调度还没有结束</br> 908-写入任务正在在排队中（平台资源）</br> 909-写入任务被拒绝执行，因为上一次调度还没有结束</br> 911-读取任务没有被正常开启，请检查网络是否通畅，参数是否正确</br> 912-写入任务没有被正常开启，请检查网络是否通畅，参数是否正确</br> 913-任务调度请求失败</br> 914-任务被拒绝执行，因为上一次调度还没有结束</br> 915-任务不正常运行</br> 916-任务日志上报异常</br>
  entities.[N].detail_logs.[N].position
    string    标识当前步骤属于哪一个阶段，允许如下值：ADAPTER-任务处于初始化阶段, READER-任务正在执行Reader读操作, WRITER-任务正在执行Writer写操作
  entities.[N].detail_logs.[N].position_status
    string    任务当前步骤的状态，允许如下值：NORMAL-正在运行, NODE_END-本节点正常结束, RUNTIME_CANCEL-任务被取消, TASK_END-本任务正常结束, RUNTIME_ERR-运行时异常, INTERNAL_ERR-内部程序异常
  entities.[N].detail_logs.[N].stage
    string    标识当前步骤属于哪一个FDI插件，如adapter, apireader, rdbwriter等
  entities.[N].detail_logs.[N].dirty_data_count
    integer    异常数据条数
  entities.[N].detail_logs.[N].data_count
    integer    成功数据条数
  entities.[N].detail_logs.[N].data_size
    number    成功数据大小，浮点数类型
  entities.[N].detail_logs.[N].data_size_unit
    string    成功数据大小的计量单位
  entities.[N].detail_logs.[N].spend_time
    integer    执行时长，单位：ms
  entities.[N].detail_logs.[N].remarks
    string    执行详细信息
  entities.[N].detail_logs.[N].step_begin_time
    integer    本次步骤启动时间，格式timestamp(ms)，使用UTC时区
  entities.[N].detail_logs.[N].step_end_time
    integer    本次步骤结束时间，格式timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
