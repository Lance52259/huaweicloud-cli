# ListQueries

该接口用于查询实时SQL列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/dms/queries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --cluster_id
    required    string    body    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --conditions.[N].field
    required    string    body    **参数解释**：
    字段名称。
    **取值范围**：
    systemQuery：是否隐藏系统查询。
    userName：用户名称。
    applicationName：应用名称。
    dbName：数据库名称。
    resourcePool：资源池。
    queryStatus：查询状态。
    enqueue：排队状态。
    lane：通道。
    instName：实例名称。
    pid：进程ID。
    blockTime：阻塞时间。
    duration：持续时间。
    minCpuTime：最小CPU时间。
    maxCpuTime：最大CPU时间。
    totalCpuTime：总CPU时间。
    cpuSkewPercent：CPU倾斜率。
    spillInfo：下盘信息。
    minSpillSize：最小下盘大小。
    maxSpillSize：最大下盘大小。
    averageSpillSize：平均下盘大小。
    spillSkewPercent：下盘倾斜率。
    queryBand：查询标签。
    jobName：作业名称。
    jobInst：作业实例。
    clientHostname：客户端主机名。
    clientPort：客户端端口。
    waiting：等待状态。
    estimateTotalTime：预估总时间。
    estimateLeftTime：预估剩余时间。
    controlGroup：控制组。
    minPeakMemory：最小峰值内存。
    maxPeakMemory：最大峰值内存。
    averagePeakMemory：平均峰值内存。
    memorySkewPercent：内存倾斜率。
    estimateMemory：预估内存。
    minDnTime：最小DN时间。
    maxDnTime：最大DN时间。
    averageDnTime：平均DN时间。
    dntimeSkewPercent：DN时间倾斜率。
    warning：告警。
    averagePeakIops：平均峰值IOPS。
    iopsSkewPercent：IOPS倾斜率。
    wlmStatus：WLM状态。
    wlmAttrib：WLM属性。
  --conditions.[N].operator
    required    string    body    **参数解释**：
    比较方式。
    **取值范围**：
    String类型参数：=、!=、like、not like、<>
    int类型参数：=、!=、>、<、>=、<=、<>
    boolean类型参数：=、!=
  --conditions.[N].value
    required    string    body    **参数解释**：
    字段值。
    **取值范围**：
    不涉及。
  --limit
    required    string    body    **参数解释**：
    每页显示的条目数量。
    **取值范围**：
    大于0。
  --offset
    required    string    body    **参数解释**：
    偏移量，表示从此偏移量开始查询，一般为页数减1。
    **取值范围**：
    大于等于0。
  --project_id
    required    string    body    **参数解释**：
    项目ID。获取方法请参见[获取项目ID](dws_02_0011.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --target
    required    string    body    **参数解释**：
    固定值db_queries。
    **取值范围**：
    不涉及。
  --order_by
    optional    string    body    **参数解释**：
    排序字段。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListQueries --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListQueries --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "conditions": [
      {
        "field": "value",
        "operator": "value",
        "value": "value"
      }
    ],
    "limit": "value",
    "offset": "value",
    "order_by": "value",
    "project_id": "value",
    "target": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ListQueries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    **参数解释**：
    响应码。
    **取值范围**：
    不涉及。
  msg
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
  data.queries.[N].virtual_cluster_id
    integer    **参数解释**：
    虚拟集群ID。
    **取值范围**：
    不涉及。
  data.queries.[N].ctime
    integer    **参数解释**：
    采集时间。
    **取值范围**：
    不涉及。
  data.queries.[N].pid
    string    **参数解释**：
    会话ID。
    **取值范围**：
    不涉及。
  data.queries.[N].inst_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  data.queries.[N].waiting
    boolean    **参数解释**：
    如果后台当前正等待锁则为true。
    **取值范围**：
    不涉及。
  data.queries.[N].enqueue
    string    **参数解释**：
    资源状态。
    **取值范围**：
    不涉及。
  data.queries.[N].warning
    string    **参数解释**：
    主要显示如下几类告警信息以及sql自诊断调优相关告警。
    **取值范围**：
    不涉及。
  data.queries.[N].query
    string    **参数解释**：
    查询语句。
    **取值范围**：
    不涉及。
  data.queries.[N].lane
    string    **参数解释**：
    快慢车道。
    **取值范围**：
    fast：快车道。
    slow：慢车道。
  data.queries.[N].db_name
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  data.queries.[N].priority
    string    **参数解释**：
    任务在资源池中的优先级。
    **取值范围**：
    1：最高。
    2：高。
    4：中。
    8：低。
  data.queries.[N].query_id
    string    **参数解释**：
    语句执行使用的内部查询ID。
    **取值范围**：
    不涉及。
  data.queries.[N].query_band
    string    **参数解释**：
    用于标示作业类型，可通过guc参数query_band进行设置，默认为空字符串。
    **取值范围**：
    不涉及。
  data.queries.[N].job_name
    string    **参数解释**：
    该值是从query_band的字段中取出来的，位置0。
    **取值范围**：
    不涉及。
  data.queries.[N].job_inst
    string    **参数解释**：
    该值是从query_band的字段中取出来的，位置1。
    **取值范围**：
    不涉及。
  data.queries.[N].user_name
    string    **参数解释**：
    连接到后端的用户名。
    **取值范围**：
    不涉及。
  data.queries.[N].application_name
    string    **参数解释**：
    连接到后端的应用名。
    **取值范围**：
    不涉及。
  data.queries.[N].client_address
    string    **参数解释**：
    连接到后端的客户端的IP地址。
    **取值范围**：
    不涉及。
  data.queries.[N].client_hostname
    string    **参数解释**：
    客户端的主机名。
    **取值范围**：
    不涉及。
  data.queries.[N].client_port
    string    **参数解释**：
    客户端用于与后端通讯的tcp端口号。
    **取值范围**：
    不涉及。
  data.queries.[N].start_time
    integer    **参数解释**：
    语句执行的开始时间。
    **取值范围**：
    不涉及。
  data.queries.[N].block_time
    integer    **参数解释**：
    语句执行前的阻塞时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].duration
    integer    **参数解释**：
    语句已经执行的时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].estimate_total_time
    integer    **参数解释**：
    语句执行预估总时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].estimate_left_time
    integer    **参数解释**：
    语句执行预估剩余时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].resource_pool
    string    **参数解释**：
    用户使用的资源池。
    **取值范围**：
    不涉及。
  data.queries.[N].control_group
    string    **参数解释**：
    语句所使用的cgroup。
    **取值范围**：
    不涉及。
  data.queries.[N].min_peak_memory
    integer    **参数解释**：
    语句在所有dn上的最小内存峰值，单位mb。
    **取值范围**：
    不涉及。
  data.queries.[N].max_peak_memory
    integer    **参数解释**：
    语句在所有dn上的最大内存峰值，单位mb。
    **取值范围**：
    不涉及。
  data.queries.[N].average_peak_memory
    integer    **参数解释**：
    语句执行过程中的内存使用平均值，单位mb。
    **取值范围**：
    不涉及。
  data.queries.[N].memory_skew_percent
    integer    **参数解释**：
    语句在各dn间的内存使用倾斜率。
    **取值范围**：
    不涉及。
  data.queries.[N].estimate_memory
    integer    **参数解释**：
    语句预估使用内存，单位mb。
    **取值范围**：
    不涉及。
  data.queries.[N].spill_info
    string    **参数解释**：
    语句在所有dn上的下盘信息。
    **取值范围**：
    不涉及。
  data.queries.[N].min_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的最小数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.queries.[N].max_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的最大数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.queries.[N].average_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的平均数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.queries.[N].spill_skew_percent
    integer    **参数解释**：
    若发生下盘，dn间下盘倾斜率。
    **取值范围**：
    不涉及。
  data.queries.[N].min_dn_time
    integer    **参数解释**：
    语句在所有dn上的最小执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].max_dn_time
    integer    **参数解释**：
    语句在所有dn上的最大执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].average_dn_time
    integer    **参数解释**：
    语句在所有dn上的平均执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].dntime_skew_percent
    integer    **参数解释**：
    语句在各dn间的执行时间倾斜率。
    **取值范围**：
    不涉及。
  data.queries.[N].min_cpu_time
    integer    **参数解释**：
    语句在所有dn上的最小cpu时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].max_cpu_time
    integer    **参数解释**：
    语句在所有dn上的最大cpu时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].total_cpu_time
    integer    **参数解释**：
    语句在所有dn上的cpu总时间，单位ms。
    **取值范围**：
    不涉及。
  data.queries.[N].cpu_skew_percent
    integer    **参数解释**：
    语句在各dn间的cpu时间倾斜率。
    **取值范围**：
    不涉及。
  data.queries.[N].average_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒平均io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.queries.[N].iops_skew_percent
    integer    **参数解释**：
    语句在dn间的io倾斜率。
    **取值范围**：
    不涉及。
  data.queries.[N].max_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒最大io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.queries.[N].min_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒最小io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.queries.[N].query_plan
    string    **参数解释**：
    查询计划。
    **取值范围**：
    不涉及。
  data.queries.[N].query_status
    string    **参数解释**：
    当前查询语句的实时运行状态。
    **取值范围**：
    - active：后台正在执行一个查询。
    - idle：后台正在等待一个新的客户端命令。
    - idle in transaction：后台在事务中，但是目前无法执行查询。
    - idle in transaction (aborted)：这个状态除说明事务中有某个语句导致了错误外，类似于idle in transaction
    - fastpath function call：后台正在执行一个fast-path函数。
    - disabled：如果后台禁用track_activities，则报告这个状态。
  data.queries.[N].wlm_status
    string    **参数解释**：
    当前查询语句在资源池上的运行状态。
    **取值范围**：
    pending：待生效。
    running：运行中。
    finished：结束。
    aborted：终止。
    active：正常。
    unknown：未知。
  data.queries.[N].wlm_attrib
    string    **参数解释**：
    语句的属性。
    **取值范围**：
    ordinary：普通。
    simple：简单。
    complicated：复杂。
    internal：内部。
  data.queries.[N].system_query
    boolean    **参数解释**：
    是否系统查询。
    **取值范围**：
    不涉及。
  data.queries.[N].backend_start
    integer    **参数解释**：
    该过程开始的时间，即当客户端连接服务器时。
    **取值范围**：
    不涉及。
  data.queries.[N].elapsed_time
    integer    **参数解释**：
    到目前为止的执行时间。
    **取值范围**：
    不涉及。
  data.queries.[N].curr_xact_start
    integer    **参数解释**：
    启动当前事务的时间，如果没有事务是活跃的，则为null。如果当前查询是首个事务，则这列等同于query_start列。
    **取值范围**：
    不涉及。
  data.queries.[N].state_change
    integer    **参数解释**：
    上次状态改变的时间。
    **取值范围**：
    不涉及。
  data.queries.[N].query_start
    integer    **参数解释**：
    语句执行的开始时间。
    **取值范围**：
    不涉及。
  data.queries.[N].query_elapsed_time
    integer    **参数解释**：
    语句当前为止的实际执行时间。单位：秒。
    **取值范围**：
    不涉及。
  data.status.average_query_waiting_time
    number    **参数解释**：
    平均查询等待时间。
    **取值范围**：
    不涉及。
  data.status.average_time_consumption_of_queries
    number    **参数解释**：
    平均查询耗时。
    **取值范围**：
    不涉及。
  data.status.average_time_consumption_of_sessions
    number    **参数解释**：
    平均会话耗时。
    **取值范围**：
    不涉及。
  data.status.queries_count
    integer    **参数解释**：
    查询数量。
    **取值范围**：
    不涉及。
  data.status.session_count
    integer    **参数解释**：
    会话数量。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "count": 1,
  "data": {
    "queries": [
      {
        "application_name": "workload",
        "average_dn_time": 0,
        "average_peak_iops": 0,
        "average_peak_memory": 0,
        "average_spill_size": 0,
        "backend_start": 1698998138,
        "block_time": 0,
        "client_address": "",
        "client_hostname": "",
        "client_port": "",
        "control_group": "",
        "cpu_skew_percent": 0,
        "ctime": 1699062726000,
        "curr_xact_start": 1699062726,
        "db_name": "postgres",
        "dntime_skew_percent": 0,
        "duration": 0,
        "elapsed_time": 64585,
        "enqueue": "",
        "estimate_left_time": 0,
        "estimate_memory": 0,
        "estimate_total_time": 0,
        "inst_name": "cn_5002",
        "iops_skew_percent": 0,
        "job_inst": "",
        "job_name": "",
        "lane": "fast",
        "max_cpu_time": 0,
        "max_dn_time": 0,
        "max_peak_iops": 0,
        "max_peak_memory": 0,
        "max_spill_size": 0,
        "memory_skew_percent": 0,
        "min_cpu_time": 0,
        "min_dn_time": 0,
        "min_peak_iops": 0,
        "min_peak_memory": 0,
        "min_spill_size": 0,
        "pid": "140535026615872",
        "priority": null,
        "query": "WLM fetch collect info from data nodes",
        "query_band": "",
        "query_elapsed_time": -1,
        "query_id": "145522562959854219",
        "query_plan": null,
        "query_start": 1698998142,
        "query_status": "active",
        "resource_pool": "default_pool",
        "spill_info": "",
        "spill_skew_percent": 0,
        "start_time": 0,
        "state_change": 1698998142,
        "system_query": true,
        "total_cpu_time": 0,
        "user_name": "Ruby",
        "virtual_cluster_id": 0,
        "waiting": false,
        "warning": "",
        "wlm_attrib": "ordinary",
        "wlm_status": "active"
      }
    ],
    "status": {
      "average_query_waiting_time": 0,
      "average_time_consumption_of_queries": 48799.8,
      "average_time_consumption_of_sessions": 51297.58,
      "queries_count": 19,
      "session_count": 19
    }
  },
  "msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
