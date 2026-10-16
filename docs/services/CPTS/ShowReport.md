# ShowReport

查询报告

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/task-run-infos/{{task_run_id}}/case-run-infos/{{case_run_id}}/reports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_run_id
    required    integer    path    运行用例id，报告管理中的“内外融合当前任务用例列表”接口，使用任务运行id（task_run_id）作为路径参数，可以查询到该报告关联的用例运行id集合，即返回结构体中result.case_aw_info_list[index].case_uri_i为索引为index的运行用例id（case_run_id）。
  --task_run_id
    required    integer    path    运行任务id，即报告id。启动任务（更新任务状态或批量启停任务）接口，会返回运行任务id。
  --brokens_limit_count
    required    integer    query    曲线图点数
```

## 请求示例

```bash
hcloud CPTS ShowReport --cli-profile=profileName --project_id=value --case_run_id=1 --task_run_id=1 --brokens_limit_count=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  extend
    string    扩展信息
  result.brokens.brand_brokens.recBytes.[N]
    array<number>    接收字节数
  result.brokens.brand_brokens.sentBytes.[N]
    array<number>    发送字节数
  result.brokens.commonTimestamps.[N]
    array<string>    时间戳
  result.brokens.respcode_brokens.checkPointFailed.[N]
    array<number>    校验失败
  result.brokens.respcode_brokens.error.[N]
    array<number>    异常请求
  result.brokens.respcode_brokens.othersFailed.[N]
    array<number>    其他失败
  result.brokens.respcode_brokens.parsedFailed.[N]
    array<number>    解析失败
  result.brokens.respcode_brokens.refusedFailed.[N]
    array<number>    连接被拒
  result.brokens.respcode_brokens.success.[N]
    array<number>    成功请求
  result.brokens.respcode_brokens.timeout.[N]
    array<number>    超时失败
  result.brokens.tps_brokens.average.[N]
    array<number>    平均响应时间
  result.brokens.tps_brokens.tps.[N]
    array<number>    tps
  result.brokens.vusers_brokens.vusers.[N]
    array<number>    虚拟用户数
  result.details.data.[N].customTransactions.[N]
    array<string>    自定义事务数据
  result.details.data.[N].detailDatas.[N].averageRespTime
    number    平均响应时间
  result.details.data.[N].detailDatas.[N].avgRecBytes
    number    平均接收字节数
  result.details.data.[N].detailDatas.[N].avgSentBytes
    number    平均发送字节数
  result.details.data.[N].detailDatas.[N].avgTranRespTime
    number    事务平均响应时间
  result.details.data.[N].detailDatas.[N].caseUri
    string    用例Uri
  result.details.data.[N].detailDatas.[N].createTime
    string    创建时间
  result.details.data.[N].detailDatas.[N].currentThreadNum
    number    最大并发数
  result.details.data.[N].detailDatas.[N].detailId
    string    详情id
  result.details.data.[N].detailDatas.[N].endTime
    string    结束时间
  result.details.data.[N].detailDatas.[N].errorCount
    number    失败请求数
  result.details.data.[N].detailDatas.[N].errorEventsCount
    number    ERROR级别的事件个数
  result.details.data.[N].detailDatas.[N].failedAssert
    number    断言失败
  result.details.data.[N].detailDatas.[N].failedOthers
    number    其他失败
  result.details.data.[N].detailDatas.[N].failedParsed
    number    解析失败
  result.details.data.[N].detailDatas.[N].failedRefused
    number    连接被拒
  result.details.data.[N].detailDatas.[N].failedTimeout
    number    超时失败
  result.details.data.[N].detailDatas.[N].id
    string    id
  result.details.data.[N].detailDatas.[N].isAW
    boolean    是否aw
  result.details.data.[N].detailDatas.[N].max
    number    最大响应时间
  result.details.data.[N].detailDatas.[N].maxRecBytes
    number    最大接收字节数
  result.details.data.[N].detailDatas.[N].maxRespTime
    number    探底最大响应时间
  result.details.data.[N].detailDatas.[N].maxSentBytes
    number    最大发送字节数
  result.details.data.[N].detailDatas.[N].maxTranRespTime
    number    事务最大响应时间
  result.details.data.[N].detailDatas.[N].min
    number    最小响应时间
  result.details.data.[N].detailDatas.[N].minNetworkTraffic
    number    最小带宽
  result.details.data.[N].detailDatas.[N].name
    string    名字
  result.details.data.[N].detailDatas.[N].requests
    number    请求数
  result.details.data.[N].detailDatas.[N].result
    number    aw执行结果
  result.details.data.[N].detailDatas.[N].startTime
    string    开始时间
  result.details.data.[N].detailDatas.[N].status
    number    用例状态
  result.details.data.[N].detailDatas.[N].successCount
    number    成功请求数
  result.details.data.[N].detailDatas.[N].successRate
    number    成功率
  result.details.data.[N].detailDatas.[N].sum1xx
    number    1xx请求数
  result.details.data.[N].detailDatas.[N].sum2xx
    number    2xx请求数
  result.details.data.[N].detailDatas.[N].sum3xx
    number    3xx请求数
  result.details.data.[N].detailDatas.[N].sum4xx
    number    4xx请求数
  result.details.data.[N].detailDatas.[N].sum5xx
    number    5xx请求数
  result.details.data.[N].detailDatas.[N].taskId
    string    任务id_轮次
  result.details.data.[N].detailDatas.[N].taskProjectId
    string    任务id
  result.details.data.[N].detailDatas.[N].taskStatus
    number    任务状态
  result.details.data.[N].detailDatas.[N].testCaseUri
    string    用例uri
  result.details.data.[N].detailDatas.[N].tp50
    number    tp50
  result.details.data.[N].detailDatas.[N].tp75
    number    tp75
  result.details.data.[N].detailDatas.[N].tp90
    number    tp90
  result.details.data.[N].detailDatas.[N].tp95
    number    tp95
  result.details.data.[N].detailDatas.[N].tp99
    number    tp99
  result.details.data.[N].detailDatas.[N].tps
    number    tps
  result.details.data.[N].detailDatas.[N].tranTPS
    number    事务tps
  result.details.data.[N].detailDatas.[N].transactionId
    string    事务id
  result.details.data.[N].detailDatas.[N].transactionSuccess
    number    事务成功率
  result.details.data.[N].detailDatas.[N].transactionalSuccessRate
    number    事务成功率
  result.details.data.[N].detailDatas.[N].transactionalTps
    number    自定义事务tps
  result.details.data.[N].detailDatas.[N].transactionalTpsSuccess
    number    自定义事务成功率
  result.details.data.[N].detailDatas.[N].transactions
    number    事务数
  result.details.data.[N].detailDatas.[N].updateTime
    string    更新时间
  result.details.data.[N].detailDatas.[N].vum
    number    分钟*并发数
  result.details.data.[N].detailDatas.[N].avgNetworkTraffic
    number    平均带宽
  result.details.data.[N].detailDatas.[N].maxNetworkTraffic
    number    最大带宽
  result.details.data.[N].performance.averageRespTime
    number    平均响应时间
  result.details.data.[N].performance.avgNetworkTraffic
    number    平均带宽
  result.details.data.[N].performance.avgRecBytes
    number    平均下行带宽
  result.details.data.[N].performance.avgSentBytes
    number    平均上行带宽
  result.details.data.[N].performance.avgTranRespTime
    number    事务平均响应时间
  result.details.data.[N].performance.caseUri
    string    用例Uri
  result.details.data.[N].performance.createTime
    string    创建时间
  result.details.data.[N].performance.currentThreadNum
    number    最大并发数
  result.details.data.[N].performance.detailId
    string    详情id
  result.details.data.[N].performance.endTime
    string    结束时间
  result.details.data.[N].performance.errorCount
    number    失败请求数
  result.details.data.[N].performance.errorEventsCount
    number    ERROR级别的事件个数
  result.details.data.[N].performance.failedAssert
    number    断言失败
  result.details.data.[N].performance.failedOthers
    number    其他失败
  result.details.data.[N].performance.failedParsed
    number    解析失败
  result.details.data.[N].performance.failedRefused
    number    连接被拒
  result.details.data.[N].performance.failedTimeout
    number    超时失败
  result.details.data.[N].performance.id
    string    id
  result.details.data.[N].performance.isAW
    boolean    是否aw
  result.details.data.[N].performance.max
    number    最大响应时间
  result.details.data.[N].performance.maxNetworkTraffic
    number    最大带宽
  result.details.data.[N].performance.maxRecBytes
    number    最大接收字节数
  result.details.data.[N].performance.maxRespTime
    number    探底结果：响应时间
  result.details.data.[N].performance.maxSentBytes
    number    最大发送带宽
  result.details.data.[N].performance.maxTranRespTime
    number    事务最大响应时间
  result.details.data.[N].performance.min
    number    最小响应时间
  result.details.data.[N].performance.minNetworkTraffic
    number    最小带宽
  result.details.data.[N].performance.name
    string    名称
  result.details.data.[N].performance.requests
    number    请求数
  result.details.data.[N].performance.result
    number    用例/aw的执行结果
  result.details.data.[N].performance.startTime
    string    开始时间
  result.details.data.[N].performance.status
    number    用例状态
  result.details.data.[N].performance.successCount
    number    成功数
  result.details.data.[N].performance.successRate
    number    成功率
  result.details.data.[N].performance.sum1xx
    number    1xx响应码计数
  result.details.data.[N].performance.sum2xx
    number    2xx响应码计数
  result.details.data.[N].performance.sum3xx
    number    3xx响应码计数
  result.details.data.[N].performance.sum4xx
    number    4xx响应码计数
  result.details.data.[N].performance.sum5xx
    number    5xx响应码计数
  result.details.data.[N].performance.taskId
    string    任务id_轮次
  result.details.data.[N].performance.taskProjectId
    string    任务id
  result.details.data.[N].performance.taskStatus
    number    任务状态
  result.details.data.[N].performance.testCaseUri
    string    用例uri
  result.details.data.[N].performance.tp50
    number    tp50
  result.details.data.[N].performance.tp75
    number    tp75
  result.details.data.[N].performance.tp90
    number    tp90
  result.details.data.[N].performance.tp95
    number    tp95
  result.details.data.[N].performance.tp99
    number    tp99
  result.details.data.[N].performance.tp999
    number    tp999
  result.details.data.[N].performance.tp9999
    number    tp9999
  result.details.data.[N].performance.tps
    number    tps
  result.details.data.[N].performance.tranTPS
    number    事务TPS
  result.details.data.[N].performance.transactionId
    string    事务id
  result.details.data.[N].performance.transactionSuccess
    number    成功事务数
  result.details.data.[N].performance.transactionalSuccessRate
    number    事务成功率
  result.details.data.[N].performance.transactionalTps
    number    自定义事务tps
  result.details.data.[N].performance.transactionalTpsSuccess
    number    自定义事务成功率
  result.details.data.[N].performance.transactions
    number    事务数
  result.details.data.[N].performance.updateTime
    string    更新时间
  result.details.data.[N].performance.vum
    number    分钟数*并发数
  result.details.pageIndex
    integer    页码
  result.details.pageSize
    integer    每页大小
  result.details.total
    integer    总记录数
  result.outline.avgResponseTime
    number    平均响应时间
  result.outline.branchId
    string    分支id
  result.outline.branchName
    string    分支名称
  result.outline.caseRetry
    number    用例重试次数
  result.outline.completeNum
    number    已完成的用例数
  result.outline.duration
    number    持续时间
  result.outline.endTime
    string    结束时间
  result.outline.executedNum
    number    已执行用例数
  result.outline.iterationUri
    string    迭代id
  result.outline.kpiCaseCount
    number    kpi用例数
  result.outline.kpiCaseExecuteCount
    number    kpi用例执行次数
  result.outline.kpiCasePassCount
    number    kpi用例通过次数
  result.outline.maxUsers
    number    最大并发数
  result.outline.passNum
    number    结果为pass的用例数
  result.outline.stage
    number    阶段id
  result.outline.stageName
    string    阶段名称
  result.outline.startTime
    string    开始时间
  result.outline.successRate
    number    成功率
  result.outline.taskStatus
    number    任务状态
  result.outline.totalNum
    number    总用例数
  result.outline.tps
    number    性能tps指标
  result.outline.versionUri
    string    分支uri
  result.outline.projectId
    string    工程id
  result.outline.serviceId
    string    服务id
  result.outline.progressState
    string    内部版本字段，已弃用，待删除
  result.outline.createBy
    string    报告执行人
  result.outline.statusValue
    string    内部版本字段，已弃用，待删除
  result.rtproportion
    string    响应时间分布
  result.taskInfo.vum
    number    分钟*并发数
  result.respTimeRange
    object    响应时间分布
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "brokens": {
      "brand_brokens": {
        "recBytes": [
          0,
          356217,
          366692,
          419077,
          565752,
          492414,
          366690,
          377168,
          502891,
          555273,
          440028,
          366691,
          335260,
          565752,
          586704,
          377136,
          377136,
          261900,
          565704,
          523800,
          356184,
          366660,
          366665,
          565757,
          502896,
          377170,
          366693,
          419079,
          565754,
          429556,
          356214,
          345738,
          429553,
          523846,
          440029,
          356215,
          366690,
          419073,
          555275,
          440029,
          366691,
          366691,
          513370,
          607660,
          345708,
          356184,
          356184,
          544752,
          544752,
          345708,
          356184,
          345708,
          586706,
          502891,
          366690,
          366692,
          419076,
          555276,
          450496,
          356184,
          345708,
          0
        ],
        "sentBytes": [
          0,
          1802,
          1855,
          2120,
          2862,
          2491,
          1855,
          1908,
          2544,
          2809,
          2226,
          1855,
          1696,
          2862,
          2968,
          1908,
          1908,
          1325,
          2862,
          2650,
          1802,
          1855,
          1855,
          2862,
          2544,
          1908,
          1855,
          2120,
          2862,
          2173,
          1802,
          1749,
          2173,
          2650,
          2226,
          1802,
          1855,
          2120,
          2809,
          2226,
          1855,
          1855,
          2597,
          3074,
          1749,
          1802,
          1802,
          2756,
          2756,
          1749,
          1802,
          1749,
          2968,
          2544,
          1855,
          1855,
          2120,
          2809,
          2332,
          1802,
          1749,
          0
        ]
      },
      "commonTimestamps": [
        "2022-09-16 19:18:15",
        "2022-09-16 19:18:16",
        "2022-09-16 19:18:17",
        "2022-09-16 19:18:18",
        "2022-09-16 19:18:19",
        "2022-09-16 19:18:20",
        "2022-09-16 19:18:21",
        "2022-09-16 19:18:22",
        "2022-09-16 19:18:23",
        "2022-09-16 19:18:24",
        "2022-09-16 19:18:25",
        "2022-09-16 19:18:26",
        "2022-09-16 19:18:27",
        "2022-09-16 19:18:28",
        "2022-09-16 19:18:29",
        "2022-09-16 19:18:30",
        "2022-09-16 19:18:31",
        "2022-09-16 19:18:32",
        "2022-09-16 19:18:33",
        "2022-09-16 19:18:34",
        "2022-09-16 19:18:35",
        "2022-09-16 19:18:36",
        "2022-09-16 19:18:37",
        "2022-09-16 19:18:38",
        "2022-09-16 19:18:39",
        "2022-09-16 19:18:40",
        "2022-09-16 19:18:41",
        "2022-09-16 19:18:42",
        "2022-09-16 19:18:43",
        "2022-09-16 19:18:44",
        "2022-09-16 19:18:45",
        "2022-09-16 19:18:46",
        "2022-09-16 19:18:47",
        "2022-09-16 19:18:48",
        "2022-09-16 19:18:49",
        "2022-09-16 19:18:50",
        "2022-09-16 19:18:51",
        "2022-09-16 19:18:52",
        "2022-09-16 19:18:53",
        "2022-09-16 19:18:54",
        "2022-09-16 19:18:55",
        "2022-09-16 19:18:56",
        "2022-09-16 19:18:57",
        "2022-09-16 19:18:58",
        "2022-09-16 19:18:59",
        "2022-09-16 19:19:00",
        "2022-09-16 19:19:01",
        "2022-09-16 19:19:02",
        "2022-09-16 19:19:03",
        "2022-09-16 19:19:04",
        "2022-09-16 19:19:05",
        "2022-09-16 19:19:06",
        "2022-09-16 19:19:07",
        "2022-09-16 19:19:08",
        "2022-09-16 19:19:09",
        "2022-09-16 19:19:10",
        "2022-09-16 19:19:11",
        "2022-09-16 19:19:12",
        "2022-09-16 19:19:13",
        "2022-09-16 19:19:14",
        "2022-09-16 19:19:15",
        "2022-09-16 19:19:16"
      ],
      "respcode_brokens": {
        "checkPointFailed": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0
        ],
        "error": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          1,
          0,
          0,
          0
        ],
        "othersFailed": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          1,
          0,
          0,
          0
        ],
        "parsedFailed": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0
        ],
        "refusedFailed": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0
        ],
        "success": [
          0,
          34,
          35,
          40,
          54,
          47,
          35,
          36,
          48,
          53,
          42,
          35,
          32,
          54,
          56,
          36,
          36,
          25,
          54,
          50,
          34,
          35,
          35,
          54,
          48,
          36,
          35,
          40,
          54,
          41,
          34,
          33,
          41,
          50,
          42,
          34,
          35,
          40,
          53,
          42,
          35,
          35,
          49,
          58,
          33,
          34,
          34,
          52,
          52,
          33,
          34,
          33,
          56,
          48,
          35,
          35,
          40,
          53,
          43,
          34,
          33,
          0
        ],
        "timeout": [
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0,
          0
        ]
      },
      "tps_brokens": {
        "average": [
          0,
          13.235294342041016,
          13.800000190734863,
          11.975000381469727,
          12.240740776062012,
          12.042552947998047,
          13.514286041259766,
          12.80555534362793,
          11.645833015441895,
          13.264150619506836,
          11.071428298950195,
          11.028571128845215,
          14.5,
          11.074073791503906,
          11.232142448425293,
          12.027777671813965,
          12.027777671813965,
          24.760000228881836,
          12,
          12.380000114440918,
          12,
          12.228571891784668,
          13.085714340209961,
          12.185185432434082,
          12.020833015441895,
          12,
          12.199999809265137,
          12.925000190734863,
          12,
          12.682927131652832,
          13.058823585510254,
          13.303030014038086,
          13.12195110321045,
          13.180000305175781,
          13.023809432983398,
          13.058823585510254,
          13.199999809265137,
          13.550000190734863,
          12.867924690246582,
          11.928571701049805,
          12.028571128845215,
          12.199999809265137,
          11.979591369628906,
          11.965517044067383,
          13.666666984558105,
          12.029411315917969,
          12.20588207244873,
          12.057692527770996,
          12.076923370361328,
          13.303030014038086,
          12,
          12.21212100982666,
          12.267857551574707,
          12.166666984558105,
          13.171428680419922,
          12.114285469055176,
          12,
          12.037735939025879,
          12.522727012634277,
          12,
          12.696969985961914,
          0
        ],
        "tps": [
          0,
          34,
          35,
          40,
          54,
          47,
          35,
          36,
          48,
          53,
          42,
          35,
          32,
          54,
          56,
          36,
          36,
          25,
          54,
          50,
          34,
          35,
          35,
          54,
          48,
          36,
          35,
          40,
          54,
          41,
          34,
          33,
          41,
          50,
          42,
          34,
          35,
          40,
          53,
          42,
          35,
          35,
          49,
          58,
          33,
          34,
          34,
          52,
          52,
          33,
          34,
          33,
          56,
          48,
          35,
          35,
          40,
          53,
          44,
          34,
          33,
          0
        ]
      },
      "vusers_brokens": {
        "vusers": [
          0,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1,
          1
        ]
      }
    },
    "details": {
      "data": [
        {
          "customTransactions": [],
          "detailDatas": [
            {
              "averageRespTime": 12.52,
              "avgNetworkTraffic": 0,
              "avgRecBytes": 10472.426150121066,
              "avgSentBytes": 53,
              "avgTranRespTime": 0,
              "caseUri": "33321",
              "createTime": "2022-09-16T19:18:01+08:00",
              "currentThreadNum": 1,
              "detailId": "6969830689306988545",
              "endTime": "2022-09-16T19:19:16+08:00",
              "errorCount": 1,
              "errorEventsCount": 0,
              "failedAssert": 0,
              "failedOthers": 1,
              "failedParsed": 0,
              "failedRefused": 0,
              "failedTimeout": 0,
              "id": "2391655",
              "isAW": true,
              "max": 331,
              "maxNetworkTraffic": 0,
              "maxRecBytes": 555275,
              "maxRespTime": 331,
              "maxSentBytes": 2809,
              "maxTranRespTime": 331,
              "min": 11,
              "minNetworkTraffic": 0,
              "name": "Msg-40123",
              "requests": 2478,
              "result": 0,
              "startTime": "2022-09-16T19:18:16+08:00",
              "status": 15,
              "successCount": 2477,
              "successRate": 99.95,
              "sum1xx": 0,
              "sum2xx": 2477,
              "sum3xx": 0,
              "sum4xx": 0,
              "sum5xx": 0,
              "taskId": "az-4-29530_1",
              "taskProjectId": "az-4-29530",
              "taskStatus": 6,
              "testCaseUri": "16674",
              "tp50": 12,
              "tp75": 12,
              "tp90": 13,
              "tp95": 13,
              "tp99": 24,
              "tps": 41.3,
              "tranTPS": 0,
              "transactionId": "",
              "transactionSuccess": null,
              "transactionalSuccessRate": 0,
              "transactionalTps": 0,
              "transactionalTpsSuccess": 0,
              "transactions": null,
              "updateTime": "2022-09-16T19:19:34+08:00",
              "vum": 1
            }
          ],
          "performance": {
            "averageRespTime": 12.52,
            "avgNetworkTraffic": 0,
            "avgRecBytes": 10472.426150121066,
            "avgSentBytes": 53,
            "avgTranRespTime": 12.52,
            "caseUri": "33321",
            "createTime": "2022-09-16T19:18:01+08:00",
            "currentThreadNum": 1,
            "detailId": "6969830689306988544",
            "endTime": "2022-09-16T19:19:16+08:00",
            "errorCount": 1,
            "errorEventsCount": 0,
            "failedAssert": 0,
            "failedOthers": 1,
            "failedParsed": 0,
            "failedRefused": 0,
            "failedTimeout": 0,
            "id": "2391655",
            "isAW": false,
            "max": 331,
            "maxNetworkTraffic": 0,
            "maxRecBytes": 555275,
            "maxRespTime": 331,
            "maxSentBytes": 2809,
            "maxTranRespTime": 331,
            "min": 11,
            "minNetworkTraffic": 0,
            "name": "ccc",
            "requests": 2478,
            "result": 0,
            "startTime": "2022-09-16T19:18:16+08:00",
            "status": 15,
            "successCount": 2477,
            "successRate": 99.95,
            "sum1xx": 0,
            "sum2xx": 2477,
            "sum3xx": 0,
            "sum4xx": 0,
            "sum5xx": 0,
            "taskId": "az-4-29530_1",
            "taskProjectId": "az-4-29530",
            "taskStatus": 6,
            "testCaseUri": "16674",
            "tp50": 12,
            "tp75": 12,
            "tp90": 13,
            "tp95": 13,
            "tp99": 24,
            "tp999": 60,
            "tp9999": 331,
            "tps": 41.3,
            "tranTPS": 41.3,
            "transactionId": null,
            "transactionSuccess": 2477,
            "transactionalSuccessRate": 99.95964487489911,
            "transactionalTps": 0,
            "transactionalTpsSuccess": 0,
            "transactions": 2478,
            "updateTime": "2022-09-16T19:19:34+08:00",
            "vum": 1
          }
        }
      ],
      "pageIndex": 1,
      "pageSize": 5,
      "total": 1
    },
    "outline": {
      "avgResponseTime": 12.518563357546409,
      "branchId": null,
      "branchName": null,
      "caseRetry": 0,
      "completeNum": 1,
      "duration": 60,
      "endTime": "2022-09-16T19:19:16+08:00",
      "executedNum": 1,
      "iterationUri": null,
      "kpiCaseCount": 1,
      "kpiCaseExecuteCount": 1,
      "kpiCasePassCount": 1,
      "maxUsers": 1,
      "passNum": 1,
      "projectId": "14509",
      "serviceId": "17543",
      "stage": 1,
      "stageName": "Alpha",
      "startTime": "2022-09-16T19:18:16+08:00",
      "successRate": 99.95,
      "taskStatus": 6,
      "totalNum": 1,
      "tps": 41.3,
      "versionUri": null
    },
    "respTimeRange": {
      "0~50ms": "100.0%(2472)",
      "1~2s": "0.0%(0)",
      "200~500ms": "0.0%(1)",
      "2~3s": "0.0%(0)",
      "3~4s": "0.0%(0)",
      "4~5s": "0.0%(0)",
      "500ms~1s": "0.0%(0)",
      "50~200ms": "0.0%(5)",
      "\u003e5s": "0.0%(0)"
    },
    "rtproportion": null,
    "taskInfo": {
      "vum": 1
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
