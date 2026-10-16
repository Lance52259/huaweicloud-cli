# ShowQueryDetail

查询SQL执行信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/queries/{{query_id}}`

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
  --query_id
    required    string    path    **参数解释**：
    查询ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --ctime
    optional    integer    query    **参数解释**：
    采集时间，时间戳。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowQueryDetail --cli-profile=profileName --project_id=value --cluster_id=value --query_id=value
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
  data.virtual_cluster_id
    integer    **参数解释**：
    虚拟集群ID。
    **取值范围**：
    不涉及。
  data.ctime
    integer    **参数解释**：
    采集时间。
    **取值范围**：
    不涉及。
  data.pid
    string    **参数解释**：
    会话ID。
    **取值范围**：
    不涉及。
  data.inst_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  data.waiting
    boolean    **参数解释**：
    如果后台当前正等待锁则为true。
    **取值范围**：
    不涉及。
  data.enqueue
    string    **参数解释**：
    资源状态。
    **取值范围**：
    不涉及。
  data.warning
    string    **参数解释**：
    主要显示如下几类告警信息以及sql自诊断调优相关告警。
    **取值范围**：
    不涉及。
  data.query
    string    **参数解释**：
    查询语句。
    **取值范围**：
    不涉及。
  data.lane
    string    **参数解释**：
    快慢车道。
    **取值范围**：
    fast：快车道。
    slow：慢车道。
  data.db_name
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  data.priority
    string    **参数解释**：
    任务在资源池中的优先级。
    **取值范围**：
    1：最高。
    2：高。
    4：中。
    8：低。
  data.query_id
    string    **参数解释**：
    语句执行使用的内部查询ID。
    **取值范围**：
    不涉及。
  data.query_band
    string    **参数解释**：
    用于标示作业类型，可通过guc参数query_band进行设置，默认为空字符串。
    **取值范围**：
    不涉及。
  data.job_name
    string    **参数解释**：
    该值是从query_band的字段中取出来的，位置0。
    **取值范围**：
    不涉及。
  data.job_inst
    string    **参数解释**：
    该值是从query_band的字段中取出来的，位置1。
    **取值范围**：
    不涉及。
  data.user_name
    string    **参数解释**：
    连接到后端的用户名。
    **取值范围**：
    不涉及。
  data.application_name
    string    **参数解释**：
    连接到后端的应用名。
    **取值范围**：
    不涉及。
  data.client_address
    string    **参数解释**：
    连接到后端的客户端的IP地址。
    **取值范围**：
    不涉及。
  data.client_hostname
    string    **参数解释**：
    客户端的主机名。
    **取值范围**：
    不涉及。
  data.client_port
    string    **参数解释**：
    客户端用于与后端通讯的tcp端口号。
    **取值范围**：
    不涉及。
  data.start_time
    integer    **参数解释**：
    语句执行的开始时间。
    **取值范围**：
    不涉及。
  data.block_time
    integer    **参数解释**：
    语句执行前的阻塞时间，单位ms。
    **取值范围**：
    不涉及。
  data.duration
    integer    **参数解释**：
    语句已经执行的时间，单位ms。
    **取值范围**：
    不涉及。
  data.estimate_total_time
    integer    **参数解释**：
    语句执行预估总时间，单位ms。
    **取值范围**：
    不涉及。
  data.estimate_left_time
    integer    **参数解释**：
    语句执行预估剩余时间，单位ms。
    **取值范围**：
    不涉及。
  data.resource_pool
    string    **参数解释**：
    用户使用的资源池。
    **取值范围**：
    不涉及。
  data.control_group
    string    **参数解释**：
    语句所使用的cgroup。
    **取值范围**：
    不涉及。
  data.min_peak_memory
    integer    **参数解释**：
    语句在所有dn上的最小内存峰值，单位mb。
    **取值范围**：
    不涉及。
  data.max_peak_memory
    integer    **参数解释**：
    语句在所有dn上的最大内存峰值，单位mb。
    **取值范围**：
    不涉及。
  data.average_peak_memory
    integer    **参数解释**：
    语句执行过程中的内存使用平均值，单位mb。
    **取值范围**：
    不涉及。
  data.memory_skew_percent
    integer    **参数解释**：
    语句在各dn间的内存使用倾斜率。
    **取值范围**：
    不涉及。
  data.estimate_memory
    integer    **参数解释**：
    语句预估使用内存，单位mb。
    **取值范围**：
    不涉及。
  data.spill_info
    string    **参数解释**：
    语句在所有dn上的下盘信息。
    **取值范围**：
    不涉及。
  data.min_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的最小数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.max_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的最大数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.average_spill_size
    integer    **参数解释**：
    若发生下盘，所有dn上下盘的平均数据量 (单位mb) 默认为0。
    **取值范围**：
    不涉及。
  data.spill_skew_percent
    integer    **参数解释**：
    若发生下盘，dn间下盘倾斜率。
    **取值范围**：
    不涉及。
  data.min_dn_time
    integer    **参数解释**：
    语句在所有dn上的最小执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.max_dn_time
    integer    **参数解释**：
    语句在所有dn上的最大执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.average_dn_time
    integer    **参数解释**：
    语句在所有dn上的平均执行时间，单位ms。
    **取值范围**：
    不涉及。
  data.dntime_skew_percent
    integer    **参数解释**：
    语句在各dn间的执行时间倾斜率。
    **取值范围**：
    不涉及。
  data.min_cpu_time
    integer    **参数解释**：
    语句在所有dn上的最小cpu时间，单位ms。
    **取值范围**：
    不涉及。
  data.max_cpu_time
    integer    **参数解释**：
    语句在所有dn上的最大cpu时间，单位ms。
    **取值范围**：
    不涉及。
  data.total_cpu_time
    integer    **参数解释**：
    语句在所有dn上的cpu总时间，单位ms。
    **取值范围**：
    不涉及。
  data.cpu_skew_percent
    integer    **参数解释**：
    语句在各dn间的cpu时间倾斜率。
    **取值范围**：
    不涉及。
  data.average_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒平均io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.iops_skew_percent
    integer    **参数解释**：
    语句在dn间的io倾斜率。
    **取值范围**：
    不涉及。
  data.max_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒最大io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.min_peak_iops
    integer    **参数解释**：
    语句在所有dn上的每秒最小io峰值（列存单位是次/s，行存单位是万次/s）。
    **取值范围**：
    不涉及。
  data.query_plan
    string    **参数解释**：
    查询计划。
    **取值范围**：
    不涉及。
  data.query_status
    string    **参数解释**：
    当前查询语句的实时运行状态。
    **取值范围**：
    - active：后台正在执行一个查询。
    - idle：后台正在等待一个新的客户端命令。
    - idle in transaction：后台在事务中，但是目前无法执行查询。
    - idle in transaction (aborted)：这个状态除说明事务中有某个语句导致了错误外，类似于idle in transaction
    - fastpath function call：后台正在执行一个fast-path函数。
    - disabled：如果后台禁用track_activities，则报告这个状态。
  data.wlm_status
    string    **参数解释**：
    当前查询语句在资源池上的运行状态。
    **取值范围**：
    pending：待生效。
    running：运行中。
    finished：结束。
    aborted：终止。
    active：正常。
    unknown：未知。
  data.wlm_attrib
    string    **参数解释**：
    语句的属性。
    **取值范围**：
    ordinary：普通。
    simple：简单。
    complicated：复杂。
    internal：内部。
  data.system_query
    boolean    **参数解释**：
    是否系统查询。
    **取值范围**：
    不涉及。
  data.backend_start
    integer    **参数解释**：
    该过程开始的时间，即当客户端连接服务器时。
    **取值范围**：
    不涉及。
  data.elapsed_time
    integer    **参数解释**：
    到目前为止的执行时间。
    **取值范围**：
    不涉及。
  data.curr_xact_start
    integer    **参数解释**：
    启动当前事务的时间，如果没有事务是活跃的，则为null。如果当前查询是首个事务，则这列等同于query_start列。
    **取值范围**：
    不涉及。
  data.state_change
    integer    **参数解释**：
    上次状态改变的时间。
    **取值范围**：
    不涉及。
  data.query_start
    integer    **参数解释**：
    语句执行的开始时间。
    **取值范围**：
    不涉及。
  data.query_elapsed_time
    integer    **参数解释**：
    语句当前为止的实际执行时间。单位：秒。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "application_name": "workload",
    "average_dn_time": 0,
    "average_peak_iops": 0,
    "average_peak_memory": 0,
    "average_spill_size": 0,
    "backend_start": 0,
    "block_time": 0,
    "client_address": "",
    "client_hostname": "",
    "client_port": "",
    "control_group": "",
    "cpu_skew_percent": 0,
    "ctime": 1699062846000,
    "curr_xact_start": 0,
    "db_name": "postgres",
    "dntime_skew_percent": 0,
    "duration": 0,
    "elapsed_time": 0,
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
    "query_elapsed_time": 0,
    "query_id": "145522562959855061",
    "query_plan": "",
    "query_start": 0,
    "query_status": "active",
    "resource_pool": "default_pool",
    "spill_info": "",
    "spill_skew_percent": 0,
    "start_time": 0,
    "state_change": 0,
    "system_query": false,
    "total_cpu_time": 0,
    "user_name": "Ruby",
    "virtual_cluster_id": 0,
    "waiting": false,
    "warning": "",
    "wlm_attrib": "ordinary",
    "wlm_status": "active"
  },
  "msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
