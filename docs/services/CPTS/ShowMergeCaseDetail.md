# ShowMergeCaseDetail

查询用例报告详情

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/task-run-infos/{{task_run_id}}/case-run-infos/{{case_run_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_run_id
    required    integer    path    运行用例id，通过报告管理中的“内外融合当前任务用例列表”接口获取：使用任务运行id（task_run_id）作为路径参数，可以查询到该报告关联的用例运行id集合，即返回结构体中result.case_aw_info_list[index].case_uri_i为索引为index的运行用例id（case_run_id）。
  --task_run_id
    required    integer    path    运行任务id，即报告id。启动任务（更新任务状态或批量启停任务）接口，会返回运行任务id。
```

## 请求示例

```bash
hcloud CPTS ShowMergeCaseDetail --cli-profile=profileName --project_id=value --case_run_id=1 --task_run_id=1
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
    object    扩展信息
  result.detail.customTransactions.[N].MaxSuccessRateCheckPoint
    number    最大成功率检查点
  result.detail.customTransactions.[N].alias
    string    别名
  result.detail.customTransactions.[N].averageRespTime
    number    平均响应时间
  result.detail.customTransactions.[N].averageRespTimeCheckPoint
    number    平均响应时间检查点
  result.detail.customTransactions.[N].averageRespTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.customTransactions.[N].avgNetworkTraffic
    number    平均带宽
  result.detail.customTransactions.[N].avgRecBytes
    number    平均下行带宽
  result.detail.customTransactions.[N].avgRecBytesCheckPoint
    number    平均下行带宽检查点
  result.detail.customTransactions.[N].avgRecBytesCheckRes
    boolean    平均下行带宽检查结果
  result.detail.customTransactions.[N].avgSentBytes
    number    平均上行带宽
  result.detail.customTransactions.[N].avgSentBytesCheckPoint
    number    平均上行带宽检查点
  result.detail.customTransactions.[N].avgSentBytesCheckRes
    boolean    平均上行带宽检查结果
  result.detail.customTransactions.[N].avgTranRespTime
    number    事务平均响应时间
  result.detail.customTransactions.[N].avgTranRespTimeCheckPoint
    number    事务平均响应时间检查点
  result.detail.customTransactions.[N].avgTranRespTimeCheckRes
    boolean    事务平均响应时间检查结果
  result.detail.customTransactions.[N].awId
    string    请求id
  result.detail.customTransactions.[N].caseUri
    string    用例Uri
  result.detail.customTransactions.[N].checkpointResult
    boolean    所有检查点结果的汇总结果
  result.detail.customTransactions.[N].cpuUsage
    number    cpu最大使用率
  result.detail.customTransactions.[N].cpuUsageAvg
    number    cpu平均使用率
  result.detail.customTransactions.[N].cpuUsageAvgCheckPoint
    number    cpu平均使用率检查点
  result.detail.customTransactions.[N].cpuUsageAvgCheckRes
    boolean    cpu平均使用率检查结果
  result.detail.customTransactions.[N].cpuUsageCheckPoint
    number    cpu最大使用率检查点
  result.detail.customTransactions.[N].cpuUsageCheckRes
    boolean    cpu最大使用率检查结果
  result.detail.customTransactions.[N].createTime
    string    创建时间
  result.detail.customTransactions.[N].currentThreadNum
    integer    最大并发数
  result.detail.customTransactions.[N].datumType
    integer    数据类型(case/aw/transaction)
  result.detail.customTransactions.[N].dcsLatencyAvg
    number    dcs平均时延
  result.detail.customTransactions.[N].dcsLatencyAvgCheckPoint
    number    dcs平均时延检查点
  result.detail.customTransactions.[N].dcsLatencyAvgCheckRes
    boolean    dcs平均时延检查结果
  result.detail.customTransactions.[N].dcsLatencyMax
    number    dcs最大时延
  result.detail.customTransactions.[N].dcsLatencyMaxCheckPoint
    number    dcs最大时延检查点·
  result.detail.customTransactions.[N].dcsLatencyMaxCheckRes
    boolean    dcs最大时延检查结果
  result.detail.customTransactions.[N].dcsLatencyMin
    number    dcs最小时延
  result.detail.customTransactions.[N].dcsLatencyMinCheckPoint
    number    dcs最小时延检查点
  result.detail.customTransactions.[N].dcsLatencyMinCheckRes
    boolean    dcs最小时延检查结果
  result.detail.customTransactions.[N].detailId
    string    用例/aw/事务在数据库中dc_case_aw表的主键ID
  result.detail.customTransactions.[N].diskRead
    number    磁盘最大读取速度
  result.detail.customTransactions.[N].diskReadAvg
    number    磁盘平均读取速度
  result.detail.customTransactions.[N].diskReadAvgCheckPoint
    number    磁盘平均读取速度检查点
  result.detail.customTransactions.[N].diskReadAvgCheckRes
    boolean    磁盘平均读取速度检查结果
  result.detail.customTransactions.[N].diskReadCheckPoint
    number    磁盘最大读取速度检查点
  result.detail.customTransactions.[N].diskReadCheckRes
    boolean    磁盘最大读取速度检查结果
  result.detail.customTransactions.[N].diskUsage
    number    磁盘最大使用率
  result.detail.customTransactions.[N].diskUsageAvg
    number    磁盘平均使用率
  result.detail.customTransactions.[N].diskUsageAvgCheckPoint
    number    磁盘平均使用率检查点
  result.detail.customTransactions.[N].diskUsageAvgCheckRes
    boolean    磁盘平均使用率检查结果
  result.detail.customTransactions.[N].diskUsageCheckPoint
    number    磁盘最大使用率检查点
  result.detail.customTransactions.[N].diskUsageCheckRes
    boolean    磁盘最大使用率检查结果
  result.detail.customTransactions.[N].diskWrite
    number    磁盘最大写入速度
  result.detail.customTransactions.[N].diskWriteAvg
    number    磁盘平均写入速度
  result.detail.customTransactions.[N].diskWriteAvgCheckPoint
    number    磁盘平均写入速度检查点
  result.detail.customTransactions.[N].diskWriteAvgCheckRes
    boolean    磁盘平均写入速度检查结果
  result.detail.customTransactions.[N].diskWriteCheckPoint
    number    磁盘最大写入速度检查点
  result.detail.customTransactions.[N].diskWriteCheckRes
    boolean    磁盘最大写入速度检查结果
  result.detail.customTransactions.[N].duration
    integer    运行时长
  result.detail.customTransactions.[N].endTime
    string    结束时间
  result.detail.customTransactions.[N].errorCount
    integer    错误数
  result.detail.customTransactions.[N].errorEventsCount
    integer    错误事件数
  result.detail.customTransactions.[N].failedAssert
    integer    断言失败数
  result.detail.customTransactions.[N].failedOthers
    integer    其他失败数
  result.detail.customTransactions.[N].failedParsed
    integer    解析失败数
  result.detail.customTransactions.[N].failedReason
    string    失败原因
  result.detail.customTransactions.[N].failedRefused
    integer    连接拒绝失败数
  result.detail.customTransactions.[N].failedTimeout
    integer    连接超时失败数
  result.detail.customTransactions.[N].id
    string    用例在数据库中dc_testcase表的主键id
  result.detail.customTransactions.[N].isAW
    boolean    是否是aw
  result.detail.customTransactions.[N].iterationUri
    string    迭代uri
  result.detail.customTransactions.[N].kpiMonitor
    string    来源于设计服务的监控数据
  result.detail.customTransactions.[N].max
    integer    最大响应时间
  result.detail.customTransactions.[N].maxAvgTime
    number    平均响应时间
  result.detail.customTransactions.[N].maxAvgTimeCheckPoint
    number    平均响应时间检查点
  result.detail.customTransactions.[N].maxAvgTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.customTransactions.[N].maxNetworkTraffic
    integer    流量峰值
  result.detail.customTransactions.[N].maxRecBytes
    integer    最大下行带宽
  result.detail.customTransactions.[N].maxRecBytesCheckPoint
    number    最大下行带宽检查点
  result.detail.customTransactions.[N].maxRecBytesCheckRes
    boolean    最大下行带宽检查结果
  result.detail.customTransactions.[N].maxRespTime
    integer    最大响应时间
  result.detail.customTransactions.[N].maxRespTimeCheckPoint
    number    最大响应时间检查点
  result.detail.customTransactions.[N].maxRespTimeCheckRes
    boolean    最大响应时间检查结果
  result.detail.customTransactions.[N].maxRps
    integer    最大RPS
  result.detail.customTransactions.[N].maxSentBytes
    integer    最大上行带宽
  result.detail.customTransactions.[N].maxSentBytesCheckPoint
    number    最大上行带宽检查点
  result.detail.customTransactions.[N].maxSentBytesCheckRes
    boolean    最大上行带宽检查结果
  result.detail.customTransactions.[N].maxSuccessRate
    number    最大成功率
  result.detail.customTransactions.[N].maxSuccessRateCheckRes
    boolean    最大成功率检查结果
  result.detail.customTransactions.[N].maxThreadNum
    number    最大线程数
  result.detail.customTransactions.[N].maxThreadNumCheckPoint
    number    最大线程数检查点
  result.detail.customTransactions.[N].maxThreadNumCheckRes
    boolean    最大线程数检查结果
  result.detail.customTransactions.[N].maxTps
    number    最大TPS
  result.detail.customTransactions.[N].maxTpsCheckPoint
    number    最大TPS检查点
  result.detail.customTransactions.[N].maxTpsCheckRes
    boolean    最大TPS检查结果
  result.detail.customTransactions.[N].maxTranRespTime
    number    最大事务响应时间
  result.detail.customTransactions.[N].maxTranRespTimeCheckPoint
    number    最大事务响应时间检查点
  result.detail.customTransactions.[N].maxTranRespTimeCheckRes
    boolean    最大事务响应时间检查结果
  result.detail.customTransactions.[N].memoryUsage
    number    最大内存使用率
  result.detail.customTransactions.[N].memoryUsageAvg
    number    平均内存使用率
  result.detail.customTransactions.[N].memoryUsageAvgCheckPoint
    number    平均内存使用率检查点
  result.detail.customTransactions.[N].memoryUsageAvgCheckRes
    boolean    平均内存使用率检查结果
  result.detail.customTransactions.[N].memoryUsageCheckPoint
    number    最大内存使用率检查点
  result.detail.customTransactions.[N].memoryUsageCheckRes
    boolean    最大内存使用率检查结果
  result.detail.customTransactions.[N].min
    integer    最小响应时间
  result.detail.customTransactions.[N].minNetworkTraffic
    integer    流量谷值
  result.detail.customTransactions.[N].mode
    string    压力模式
  result.detail.customTransactions.[N].monitorPeakTime
    number    监控峰值时间
  result.detail.customTransactions.[N].monitorPeakTimeCheckPoint
    number    监控峰值时间检查点
  result.detail.customTransactions.[N].monitorPeakTimeCheckRes
    boolean    监控峰值时间检查结果
  result.detail.customTransactions.[N].monitorResult
    number    监控结果
  result.detail.customTransactions.[N].monitorResultCheckPoint
    number    监控结果检查点
  result.detail.customTransactions.[N].monitorResultCheckRes
    boolean    监控结果检查结果
  result.detail.customTransactions.[N].name
    string    用例/aw/事务名
  result.detail.customTransactions.[N].networkRead
    number    网络最大接收数据速度
  result.detail.customTransactions.[N].networkReadAvg
    number    网络平均接收数据速度
  result.detail.customTransactions.[N].networkReadAvgCheckPoint
    number    网络平均接收数据速度检查点
  result.detail.customTransactions.[N].networkReadAvgCheckRes
    boolean    网络平均接收数据速度检查结果
  result.detail.customTransactions.[N].networkReadCheckPoint
    number    网络最大接收数据速度检查点
  result.detail.customTransactions.[N].networkReadCheckRes
    boolean    网络最大接收数据速度检查结果
  result.detail.customTransactions.[N].networkWrite
    number    网络最大写入数据速度
  result.detail.customTransactions.[N].networkWriteAvg
    number    网络平均写入数据速度
  result.detail.customTransactions.[N].networkWriteAvgCheckPoint
    number    网络平均写入数据速度检查点
  result.detail.customTransactions.[N].networkWriteAvgCheckRes
    boolean    网络平均写入数据速度检查结果
  result.detail.customTransactions.[N].networkWriteCheckPoint
    number    网络最大写入数据速度检查点
  result.detail.customTransactions.[N].networkWriteCheckRes
    boolean    网络最大写入数据速度检查结果
  result.detail.customTransactions.[N].peakLoadStatus
    number    峰值负载状态
  result.detail.customTransactions.[N].peakLoadStatusCheckPoint
    number    峰值负载状态检查点
  result.detail.customTransactions.[N].peakLoadStatusCheckRes
    boolean    峰值负载状态检查结果
  result.detail.customTransactions.[N].peakMetric.vuser
    integer    虚拟用户数
  result.detail.customTransactions.[N].peakMetric.rps
    number    每秒事务数
  result.detail.customTransactions.[N].peakMetric.avgRT
    number    平均响应时间
  result.detail.customTransactions.[N].peakMetric.successRate
    number    成功率
  result.detail.customTransactions.[N].peakMetric.peakTime
    string    峰值时间
  result.detail.customTransactions.[N].projectId
    string    工程ID
  result.detail.customTransactions.[N].protocols.[N]
    array<string>    协议
  result.detail.customTransactions.[N].requests
    integer    请求数
  result.detail.customTransactions.[N].result
    integer    用例结果
  result.detail.customTransactions.[N].resultLog
    string    用例结果日志
  result.detail.customTransactions.[N].round
    integer    执行轮次
  result.detail.customTransactions.[N].saveAllData
    boolean    是否存储全量数据到CSS
  result.detail.customTransactions.[N].serviceId
    string    服务ID
  result.detail.customTransactions.[N].stage
    integer    阶段
  result.detail.customTransactions.[N].startTime
    string    开始时间
  result.detail.customTransactions.[N].status
    integer    任务状态
  result.detail.customTransactions.[N].streamingMediaVo.streamingPlayTimes
    integer    流媒体播放次数(流媒体aw执行次数)
  result.detail.customTransactions.[N].streamingMediaVo.streamingErrorTimes
    integer    流媒体播放出现失败的次数(失败的流媒体aw次数)
  result.detail.customTransactions.[N].streamingMediaVo.streamingSuccessRate
    number    流媒体播放成功率
  result.detail.customTransactions.[N].streamingMediaVo.sentPacketsPerSecond
    number    每秒发送数据包大小
  result.detail.customTransactions.[N].streamingMediaVo.receivedPacketsPerSecond
    number    每秒接收数据包大小
  result.detail.customTransactions.[N].streamingMediaVo.recvPackets
    number    接收数据包大小
  result.detail.customTransactions.[N].streamingMediaVo.sendPackets
    number    发送数据包大小
  result.detail.customTransactions.[N].streamingMediaVo.audioSentBytes
    number    音频发送字节大小
  result.detail.customTransactions.[N].streamingMediaVo.audioRecBytes
    number    音频接收字节大小
  result.detail.customTransactions.[N].streamingMediaVo.videoSentBytes
    number    视频发送字节大小
  result.detail.customTransactions.[N].streamingMediaVo.videoRecBytes
    number    视频接收字节大小
  result.detail.customTransactions.[N].streamingMediaVo.sumRecvKeyFrameDelay
    number    接收关键帧延迟之和
  result.detail.customTransactions.[N].streamingMediaVo.avgRecvKeyFrameDelay
    number    平均接收关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.minRecvKeyFrameDelay
    number    最小接收关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.maxRecvKeyFrameDelay
    number    最大接收关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.sumSendKeyFrameDelay
    number    发送关键帧延迟之和
  result.detail.customTransactions.[N].streamingMediaVo.avgSendKeyFrameDelay
    number    平均发送关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.minSendKeyFrameDelay
    number    最小发送关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.maxSendKeyFrameDelay
    number    最大发送关键帧延迟
  result.detail.customTransactions.[N].streamingMediaVo.keyFrameSendCnt
    number    关键帧发送次数
  result.detail.customTransactions.[N].streamingMediaVo.keyFrameReceiveCnt
    number    关键帧接收次数
  result.detail.customTransactions.[N].streamingMediaVo.tcpConnectFailed
    number    TCP连接失败数
  result.detail.customTransactions.[N].streamingMediaVo.handShakeFailed
    number    握手失败数
  result.detail.customTransactions.[N].streamingMediaVo.rtmpConnectFailed
    number    RTMP连接失败数
  result.detail.customTransactions.[N].streamingMediaVo.createStreamFailed
    number    创建流失败数
  result.detail.customTransactions.[N].streamingMediaVo.playFailed
    number    播放失败数
  result.detail.customTransactions.[N].streamingMediaVo.publishFailed
    number    发布失败数
  result.detail.customTransactions.[N].streamingMediaVo.retryFailed
    number    重试失败数
  result.detail.customTransactions.[N].streamingMediaVo.parseFileFailed
    number    解析文件失败数
  result.detail.customTransactions.[N].streamingMediaVo.illegalUrlFailed
    number    非法URL失败数
  result.detail.customTransactions.[N].streamingMediaVo.illegalFlvHeaderFailed
    number    非法FLV Header失败数
  result.detail.customTransactions.[N].streamingMediaVo.httpTimeoutFailed
    number    HTTP连接超时数
  result.detail.customTransactions.[N].streamingMediaVo.parseFlvFileFailed
    number    解析FLV文件失败数
  result.detail.customTransactions.[N].streamingMediaVo.unknownFailed
    number    未知错误数
  result.detail.customTransactions.[N].successCount
    integer    成功数
  result.detail.customTransactions.[N].successRate
    integer    成功率
  result.detail.customTransactions.[N].successRateCheckPoint
    number    成功率检查点
  result.detail.customTransactions.[N].successRateCheckRes
    boolean    成功率检查结果
  result.detail.customTransactions.[N].sum1xx
    integer    1XX响应码数量
  result.detail.customTransactions.[N].sum2xx
    integer    2XX响应码数量
  result.detail.customTransactions.[N].sum3xx
    integer    3XX响应码数量
  result.detail.customTransactions.[N].sum4xx
    integer    4XX响应码数量
  result.detail.customTransactions.[N].sum5xx
    integer    5XX响应码数量
  result.detail.customTransactions.[N].taskId
    string    任务ID
  result.detail.customTransactions.[N].taskName
    string    任务名
  result.detail.customTransactions.[N].taskProjectId
    string    任务项目ID
  result.detail.customTransactions.[N].taskStatus
    integer    任务状态
  result.detail.customTransactions.[N].testCaseUri
    string    用例基线uri
  result.detail.customTransactions.[N].tp50
    integer    TP50
  result.detail.customTransactions.[N].tp50CheckPoint
    number    TP50检查点
  result.detail.customTransactions.[N].tp50CheckRes
    boolean    TP50检查结果
  result.detail.customTransactions.[N].tp75
    integer    TP75
  result.detail.customTransactions.[N].tp75CheckPoint
    number    TP75检查点
  result.detail.customTransactions.[N].tp75CheckRes
    boolean    TP75检查结果
  result.detail.customTransactions.[N].tp85
    integer    TP85
  result.detail.customTransactions.[N].tp85CheckPoint
    number    TP85检查点
  result.detail.customTransactions.[N].tp85CheckRes
    boolean    TP85检查结果
  result.detail.customTransactions.[N].tp90
    integer    TP90
  result.detail.customTransactions.[N].tp90CheckPoint
    number    TP90检查点
  result.detail.customTransactions.[N].tp90CheckRes
    boolean    TP90检查结果
  result.detail.customTransactions.[N].tp95
    integer    TP95
  result.detail.customTransactions.[N].tp95CheckPoint
    number    TP95检查点
  result.detail.customTransactions.[N].tp95CheckRes
    boolean    TP95检查结果
  result.detail.customTransactions.[N].tp99
    integer    TP99
  result.detail.customTransactions.[N].tp999
    integer    TP99.9
  result.detail.customTransactions.[N].tp9999
    integer    TP99.99
  result.detail.customTransactions.[N].tp9999CheckPoint
    number    TP99.99检查点
  result.detail.customTransactions.[N].tp9999CheckRes
    boolean    TP99.99检查结果
  result.detail.customTransactions.[N].tp999CheckPoint
    number    TP99.9检查点
  result.detail.customTransactions.[N].tp999CheckRes
    boolean    TP99.9检查结果
  result.detail.customTransactions.[N].tp99CheckPoint
    number    TP99检查点
  result.detail.customTransactions.[N].tp99CheckRes
    boolean    TP99检查结果
  result.detail.customTransactions.[N].tps
    number    TPS
  result.detail.customTransactions.[N].tpsCheckPoint
    number    TPS检查点
  result.detail.customTransactions.[N].tpsCheckRes
    boolean    TPS检查结果
  result.detail.customTransactions.[N].tranTPS
    number    平均TPS
  result.detail.customTransactions.[N].tranTPSCheckPoint
    number    平均TPS检查点
  result.detail.customTransactions.[N].tranTPSCheckRes
    boolean    平均TPS检查结果
  result.detail.customTransactions.[N].transactionId
    string    事务ID
  result.detail.customTransactions.[N].transactionSuccess
    number    事务成功数
  result.detail.customTransactions.[N].transactions
    number    事务数
  result.detail.customTransactions.[N].transactionsCheckPoint
    number    事务数检查点
  result.detail.customTransactions.[N].transactionsCheckRes
    boolean    事务数检查结果
  result.detail.customTransactions.[N].updateTime
    string    更新时间
  result.detail.customTransactions.[N].url
    string    aw的http url
  result.detail.customTransactions.[N].userConcur
    integer    反应实时vuser数据
  result.detail.customTransactions.[N].versionUri
    string    分支uri
  result.detail.detailDatas.[N].MaxSuccessRateCheckPoint
    number    最大成功率检查点
  result.detail.detailDatas.[N].alias
    string    别名
  result.detail.detailDatas.[N].averageRespTime
    number    平均响应时间
  result.detail.detailDatas.[N].averageRespTimeCheckPoint
    number    平均响应时间检查点
  result.detail.detailDatas.[N].averageRespTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.detailDatas.[N].avgNetworkTraffic
    number    平均带宽
  result.detail.detailDatas.[N].avgRecBytes
    number    平均下行带宽
  result.detail.detailDatas.[N].avgRecBytesCheckPoint
    number    平均下行带宽检查点
  result.detail.detailDatas.[N].avgRecBytesCheckRes
    boolean    平均下行带宽检查结果
  result.detail.detailDatas.[N].avgSentBytes
    number    平均上行带宽
  result.detail.detailDatas.[N].avgSentBytesCheckPoint
    number    平均上行带宽检查点
  result.detail.detailDatas.[N].avgSentBytesCheckRes
    boolean    平均上行带宽检查结果
  result.detail.detailDatas.[N].avgTranRespTime
    number    事务平均响应时间
  result.detail.detailDatas.[N].avgTranRespTimeCheckPoint
    number    事务平均响应时间检查点
  result.detail.detailDatas.[N].avgTranRespTimeCheckRes
    boolean    事务平均响应时间检查结果
  result.detail.detailDatas.[N].awId
    string    请求id
  result.detail.detailDatas.[N].caseUri
    string    用例Uri
  result.detail.detailDatas.[N].checkpointResult
    boolean    所有检查点结果的汇总结果
  result.detail.detailDatas.[N].cpuUsage
    number    cpu最大使用率
  result.detail.detailDatas.[N].cpuUsageAvg
    number    cpu平均使用率
  result.detail.detailDatas.[N].cpuUsageAvgCheckPoint
    number    cpu平均使用率检查点
  result.detail.detailDatas.[N].cpuUsageAvgCheckRes
    boolean    cpu平均使用率检查结果
  result.detail.detailDatas.[N].cpuUsageCheckPoint
    number    cpu最大使用率检查点
  result.detail.detailDatas.[N].cpuUsageCheckRes
    boolean    cpu最大使用率检查结果
  result.detail.detailDatas.[N].createTime
    string    创建时间
  result.detail.detailDatas.[N].currentThreadNum
    integer    最大并发数
  result.detail.detailDatas.[N].datumType
    integer    数据类型(case/aw/transaction)
  result.detail.detailDatas.[N].dcsLatencyAvg
    number    dcs平均时延
  result.detail.detailDatas.[N].dcsLatencyAvgCheckPoint
    number    dcs平均时延检查点
  result.detail.detailDatas.[N].dcsLatencyAvgCheckRes
    boolean    dcs平均时延检查结果
  result.detail.detailDatas.[N].dcsLatencyMax
    number    dcs最大时延
  result.detail.detailDatas.[N].dcsLatencyMaxCheckPoint
    number    dcs最大时延检查点·
  result.detail.detailDatas.[N].dcsLatencyMaxCheckRes
    boolean    dcs最大时延检查结果
  result.detail.detailDatas.[N].dcsLatencyMin
    number    dcs最小时延
  result.detail.detailDatas.[N].dcsLatencyMinCheckPoint
    number    dcs最小时延检查点
  result.detail.detailDatas.[N].dcsLatencyMinCheckRes
    boolean    dcs最小时延检查结果
  result.detail.detailDatas.[N].detailId
    string    用例/aw/事务在数据库中dc_case_aw表的主键ID
  result.detail.detailDatas.[N].diskRead
    number    磁盘最大读取速度
  result.detail.detailDatas.[N].diskReadAvg
    number    磁盘平均读取速度
  result.detail.detailDatas.[N].diskReadAvgCheckPoint
    number    磁盘平均读取速度检查点
  result.detail.detailDatas.[N].diskReadAvgCheckRes
    boolean    磁盘平均读取速度检查结果
  result.detail.detailDatas.[N].diskReadCheckPoint
    number    磁盘最大读取速度检查点
  result.detail.detailDatas.[N].diskReadCheckRes
    boolean    磁盘最大读取速度检查结果
  result.detail.detailDatas.[N].diskUsage
    number    磁盘最大使用率
  result.detail.detailDatas.[N].diskUsageAvg
    number    磁盘平均使用率
  result.detail.detailDatas.[N].diskUsageAvgCheckPoint
    number    磁盘平均使用率检查点
  result.detail.detailDatas.[N].diskUsageAvgCheckRes
    boolean    磁盘平均使用率检查结果
  result.detail.detailDatas.[N].diskUsageCheckPoint
    number    磁盘最大使用率检查点
  result.detail.detailDatas.[N].diskUsageCheckRes
    boolean    磁盘最大使用率检查结果
  result.detail.detailDatas.[N].diskWrite
    number    磁盘最大写入速度
  result.detail.detailDatas.[N].diskWriteAvg
    number    磁盘平均写入速度
  result.detail.detailDatas.[N].diskWriteAvgCheckPoint
    number    磁盘平均写入速度检查点
  result.detail.detailDatas.[N].diskWriteAvgCheckRes
    boolean    磁盘平均写入速度检查结果
  result.detail.detailDatas.[N].diskWriteCheckPoint
    number    磁盘最大写入速度检查点
  result.detail.detailDatas.[N].diskWriteCheckRes
    boolean    磁盘最大写入速度检查结果
  result.detail.detailDatas.[N].duration
    integer    运行时长
  result.detail.detailDatas.[N].endTime
    string    结束时间
  result.detail.detailDatas.[N].errorCount
    integer    错误数
  result.detail.detailDatas.[N].errorEventsCount
    integer    错误事件数
  result.detail.detailDatas.[N].failedAssert
    integer    断言失败数
  result.detail.detailDatas.[N].failedOthers
    integer    其他失败数
  result.detail.detailDatas.[N].failedParsed
    integer    解析失败数
  result.detail.detailDatas.[N].failedReason
    string    失败原因
  result.detail.detailDatas.[N].failedRefused
    integer    连接拒绝失败数
  result.detail.detailDatas.[N].failedTimeout
    integer    连接超时失败数
  result.detail.detailDatas.[N].id
    string    用例在数据库中dc_testcase表的主键id
  result.detail.detailDatas.[N].isAW
    boolean    是否是aw
  result.detail.detailDatas.[N].iterationUri
    string    迭代uri
  result.detail.detailDatas.[N].kpiMonitor
    string    来源于设计服务的监控数据
  result.detail.detailDatas.[N].max
    integer    最大响应时间
  result.detail.detailDatas.[N].maxAvgTime
    number    平均响应时间
  result.detail.detailDatas.[N].maxAvgTimeCheckPoint
    number    平均响应时间检查点
  result.detail.detailDatas.[N].maxAvgTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.detailDatas.[N].maxNetworkTraffic
    integer    流量峰值
  result.detail.detailDatas.[N].maxRecBytes
    integer    最大下行带宽
  result.detail.detailDatas.[N].maxRecBytesCheckPoint
    number    最大下行带宽检查点
  result.detail.detailDatas.[N].maxRecBytesCheckRes
    boolean    最大下行带宽检查结果
  result.detail.detailDatas.[N].maxRespTime
    integer    最大响应时间
  result.detail.detailDatas.[N].maxRespTimeCheckPoint
    number    最大响应时间检查点
  result.detail.detailDatas.[N].maxRespTimeCheckRes
    boolean    最大响应时间检查结果
  result.detail.detailDatas.[N].maxRps
    integer    最大RPS
  result.detail.detailDatas.[N].maxSentBytes
    integer    最大上行带宽
  result.detail.detailDatas.[N].maxSentBytesCheckPoint
    number    最大上行带宽检查点
  result.detail.detailDatas.[N].maxSentBytesCheckRes
    boolean    最大上行带宽检查结果
  result.detail.detailDatas.[N].maxSuccessRate
    number    最大成功率
  result.detail.detailDatas.[N].maxSuccessRateCheckRes
    boolean    最大成功率检查结果
  result.detail.detailDatas.[N].maxThreadNum
    number    最大线程数
  result.detail.detailDatas.[N].maxThreadNumCheckPoint
    number    最大线程数检查点
  result.detail.detailDatas.[N].maxThreadNumCheckRes
    boolean    最大线程数检查结果
  result.detail.detailDatas.[N].maxTps
    number    最大TPS
  result.detail.detailDatas.[N].maxTpsCheckPoint
    number    最大TPS检查点
  result.detail.detailDatas.[N].maxTpsCheckRes
    boolean    最大TPS检查结果
  result.detail.detailDatas.[N].maxTranRespTime
    number    最大事务响应时间
  result.detail.detailDatas.[N].maxTranRespTimeCheckPoint
    number    最大事务响应时间检查点
  result.detail.detailDatas.[N].maxTranRespTimeCheckRes
    boolean    最大事务响应时间检查结果
  result.detail.detailDatas.[N].memoryUsage
    number    最大内存使用率
  result.detail.detailDatas.[N].memoryUsageAvg
    number    平均内存使用率
  result.detail.detailDatas.[N].memoryUsageAvgCheckPoint
    number    平均内存使用率检查点
  result.detail.detailDatas.[N].memoryUsageAvgCheckRes
    boolean    平均内存使用率检查结果
  result.detail.detailDatas.[N].memoryUsageCheckPoint
    number    最大内存使用率检查点
  result.detail.detailDatas.[N].memoryUsageCheckRes
    boolean    最大内存使用率检查结果
  result.detail.detailDatas.[N].min
    integer    最小响应时间
  result.detail.detailDatas.[N].minNetworkTraffic
    integer    流量谷值
  result.detail.detailDatas.[N].mode
    string    压力模式
  result.detail.detailDatas.[N].monitorPeakTime
    number    监控峰值时间
  result.detail.detailDatas.[N].monitorPeakTimeCheckPoint
    number    监控峰值时间检查点
  result.detail.detailDatas.[N].monitorPeakTimeCheckRes
    boolean    监控峰值时间检查结果
  result.detail.detailDatas.[N].monitorResult
    number    监控结果
  result.detail.detailDatas.[N].monitorResultCheckPoint
    number    监控结果检查点
  result.detail.detailDatas.[N].monitorResultCheckRes
    boolean    监控结果检查结果
  result.detail.detailDatas.[N].name
    string    用例/aw/事务名
  result.detail.detailDatas.[N].networkRead
    number    网络最大接收数据速度
  result.detail.detailDatas.[N].networkReadAvg
    number    网络平均接收数据速度
  result.detail.detailDatas.[N].networkReadAvgCheckPoint
    number    网络平均接收数据速度检查点
  result.detail.detailDatas.[N].networkReadAvgCheckRes
    boolean    网络平均接收数据速度检查结果
  result.detail.detailDatas.[N].networkReadCheckPoint
    number    网络最大接收数据速度检查点
  result.detail.detailDatas.[N].networkReadCheckRes
    boolean    网络最大接收数据速度检查结果
  result.detail.detailDatas.[N].networkWrite
    number    网络最大写入数据速度
  result.detail.detailDatas.[N].networkWriteAvg
    number    网络平均写入数据速度
  result.detail.detailDatas.[N].networkWriteAvgCheckPoint
    number    网络平均写入数据速度检查点
  result.detail.detailDatas.[N].networkWriteAvgCheckRes
    boolean    网络平均写入数据速度检查结果
  result.detail.detailDatas.[N].networkWriteCheckPoint
    number    网络最大写入数据速度检查点
  result.detail.detailDatas.[N].networkWriteCheckRes
    boolean    网络最大写入数据速度检查结果
  result.detail.detailDatas.[N].peakLoadStatus
    number    峰值负载状态
  result.detail.detailDatas.[N].peakLoadStatusCheckPoint
    number    峰值负载状态检查点
  result.detail.detailDatas.[N].peakLoadStatusCheckRes
    boolean    峰值负载状态检查结果
  result.detail.detailDatas.[N].peakMetric.vuser
    integer    虚拟用户数
  result.detail.detailDatas.[N].peakMetric.rps
    number    每秒事务数
  result.detail.detailDatas.[N].peakMetric.avgRT
    number    平均响应时间
  result.detail.detailDatas.[N].peakMetric.successRate
    number    成功率
  result.detail.detailDatas.[N].peakMetric.peakTime
    string    峰值时间
  result.detail.detailDatas.[N].projectId
    string    工程ID
  result.detail.detailDatas.[N].protocols.[N]
    array<string>    协议
  result.detail.detailDatas.[N].requests
    integer    请求数
  result.detail.detailDatas.[N].result
    integer    用例结果
  result.detail.detailDatas.[N].resultLog
    string    用例结果日志
  result.detail.detailDatas.[N].round
    integer    执行轮次
  result.detail.detailDatas.[N].saveAllData
    boolean    是否存储全量数据到CSS
  result.detail.detailDatas.[N].serviceId
    string    服务ID
  result.detail.detailDatas.[N].stage
    integer    阶段
  result.detail.detailDatas.[N].startTime
    string    开始时间
  result.detail.detailDatas.[N].status
    integer    任务状态
  result.detail.detailDatas.[N].streamingMediaVo.streamingPlayTimes
    integer    流媒体播放次数(流媒体aw执行次数)
  result.detail.detailDatas.[N].streamingMediaVo.streamingErrorTimes
    integer    流媒体播放出现失败的次数(失败的流媒体aw次数)
  result.detail.detailDatas.[N].streamingMediaVo.streamingSuccessRate
    number    流媒体播放成功率
  result.detail.detailDatas.[N].streamingMediaVo.sentPacketsPerSecond
    number    每秒发送数据包大小
  result.detail.detailDatas.[N].streamingMediaVo.receivedPacketsPerSecond
    number    每秒接收数据包大小
  result.detail.detailDatas.[N].streamingMediaVo.recvPackets
    number    接收数据包大小
  result.detail.detailDatas.[N].streamingMediaVo.sendPackets
    number    发送数据包大小
  result.detail.detailDatas.[N].streamingMediaVo.audioSentBytes
    number    音频发送字节大小
  result.detail.detailDatas.[N].streamingMediaVo.audioRecBytes
    number    音频接收字节大小
  result.detail.detailDatas.[N].streamingMediaVo.videoSentBytes
    number    视频发送字节大小
  result.detail.detailDatas.[N].streamingMediaVo.videoRecBytes
    number    视频接收字节大小
  result.detail.detailDatas.[N].streamingMediaVo.sumRecvKeyFrameDelay
    number    接收关键帧延迟之和
  result.detail.detailDatas.[N].streamingMediaVo.avgRecvKeyFrameDelay
    number    平均接收关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.minRecvKeyFrameDelay
    number    最小接收关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.maxRecvKeyFrameDelay
    number    最大接收关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.sumSendKeyFrameDelay
    number    发送关键帧延迟之和
  result.detail.detailDatas.[N].streamingMediaVo.avgSendKeyFrameDelay
    number    平均发送关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.minSendKeyFrameDelay
    number    最小发送关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.maxSendKeyFrameDelay
    number    最大发送关键帧延迟
  result.detail.detailDatas.[N].streamingMediaVo.keyFrameSendCnt
    number    关键帧发送次数
  result.detail.detailDatas.[N].streamingMediaVo.keyFrameReceiveCnt
    number    关键帧接收次数
  result.detail.detailDatas.[N].streamingMediaVo.tcpConnectFailed
    number    TCP连接失败数
  result.detail.detailDatas.[N].streamingMediaVo.handShakeFailed
    number    握手失败数
  result.detail.detailDatas.[N].streamingMediaVo.rtmpConnectFailed
    number    RTMP连接失败数
  result.detail.detailDatas.[N].streamingMediaVo.createStreamFailed
    number    创建流失败数
  result.detail.detailDatas.[N].streamingMediaVo.playFailed
    number    播放失败数
  result.detail.detailDatas.[N].streamingMediaVo.publishFailed
    number    发布失败数
  result.detail.detailDatas.[N].streamingMediaVo.retryFailed
    number    重试失败数
  result.detail.detailDatas.[N].streamingMediaVo.parseFileFailed
    number    解析文件失败数
  result.detail.detailDatas.[N].streamingMediaVo.illegalUrlFailed
    number    非法URL失败数
  result.detail.detailDatas.[N].streamingMediaVo.illegalFlvHeaderFailed
    number    非法FLV Header失败数
  result.detail.detailDatas.[N].streamingMediaVo.httpTimeoutFailed
    number    HTTP连接超时数
  result.detail.detailDatas.[N].streamingMediaVo.parseFlvFileFailed
    number    解析FLV文件失败数
  result.detail.detailDatas.[N].streamingMediaVo.unknownFailed
    number    未知错误数
  result.detail.detailDatas.[N].successCount
    integer    成功数
  result.detail.detailDatas.[N].successRate
    integer    成功率
  result.detail.detailDatas.[N].successRateCheckPoint
    number    成功率检查点
  result.detail.detailDatas.[N].successRateCheckRes
    boolean    成功率检查结果
  result.detail.detailDatas.[N].sum1xx
    integer    1XX响应码数量
  result.detail.detailDatas.[N].sum2xx
    integer    2XX响应码数量
  result.detail.detailDatas.[N].sum3xx
    integer    3XX响应码数量
  result.detail.detailDatas.[N].sum4xx
    integer    4XX响应码数量
  result.detail.detailDatas.[N].sum5xx
    integer    5XX响应码数量
  result.detail.detailDatas.[N].taskId
    string    任务ID
  result.detail.detailDatas.[N].taskName
    string    任务名
  result.detail.detailDatas.[N].taskProjectId
    string    任务项目ID
  result.detail.detailDatas.[N].taskStatus
    integer    任务状态
  result.detail.detailDatas.[N].testCaseUri
    string    用例基线uri
  result.detail.detailDatas.[N].tp50
    integer    TP50
  result.detail.detailDatas.[N].tp50CheckPoint
    number    TP50检查点
  result.detail.detailDatas.[N].tp50CheckRes
    boolean    TP50检查结果
  result.detail.detailDatas.[N].tp75
    integer    TP75
  result.detail.detailDatas.[N].tp75CheckPoint
    number    TP75检查点
  result.detail.detailDatas.[N].tp75CheckRes
    boolean    TP75检查结果
  result.detail.detailDatas.[N].tp85
    integer    TP85
  result.detail.detailDatas.[N].tp85CheckPoint
    number    TP85检查点
  result.detail.detailDatas.[N].tp85CheckRes
    boolean    TP85检查结果
  result.detail.detailDatas.[N].tp90
    integer    TP90
  result.detail.detailDatas.[N].tp90CheckPoint
    number    TP90检查点
  result.detail.detailDatas.[N].tp90CheckRes
    boolean    TP90检查结果
  result.detail.detailDatas.[N].tp95
    integer    TP95
  result.detail.detailDatas.[N].tp95CheckPoint
    number    TP95检查点
  result.detail.detailDatas.[N].tp95CheckRes
    boolean    TP95检查结果
  result.detail.detailDatas.[N].tp99
    integer    TP99
  result.detail.detailDatas.[N].tp999
    integer    TP99.9
  result.detail.detailDatas.[N].tp9999
    integer    TP99.99
  result.detail.detailDatas.[N].tp9999CheckPoint
    number    TP99.99检查点
  result.detail.detailDatas.[N].tp9999CheckRes
    boolean    TP99.99检查结果
  result.detail.detailDatas.[N].tp999CheckPoint
    number    TP99.9检查点
  result.detail.detailDatas.[N].tp999CheckRes
    boolean    TP99.9检查结果
  result.detail.detailDatas.[N].tp99CheckPoint
    number    TP99检查点
  result.detail.detailDatas.[N].tp99CheckRes
    boolean    TP99检查结果
  result.detail.detailDatas.[N].tps
    number    TPS
  result.detail.detailDatas.[N].tpsCheckPoint
    number    TPS检查点
  result.detail.detailDatas.[N].tpsCheckRes
    boolean    TPS检查结果
  result.detail.detailDatas.[N].tranTPS
    number    平均TPS
  result.detail.detailDatas.[N].tranTPSCheckPoint
    number    平均TPS检查点
  result.detail.detailDatas.[N].tranTPSCheckRes
    boolean    平均TPS检查结果
  result.detail.detailDatas.[N].transactionId
    string    事务ID
  result.detail.detailDatas.[N].transactionSuccess
    number    事务成功数
  result.detail.detailDatas.[N].transactions
    number    事务数
  result.detail.detailDatas.[N].transactionsCheckPoint
    number    事务数检查点
  result.detail.detailDatas.[N].transactionsCheckRes
    boolean    事务数检查结果
  result.detail.detailDatas.[N].updateTime
    string    更新时间
  result.detail.detailDatas.[N].url
    string    aw的http url
  result.detail.detailDatas.[N].userConcur
    integer    反应实时vuser数据
  result.detail.detailDatas.[N].versionUri
    string    分支uri
  result.detail.performance.MaxSuccessRateCheckPoint
    number    最大成功率检查点
  result.detail.performance.alias
    string    别名
  result.detail.performance.averageRespTime
    number    平均响应时间
  result.detail.performance.averageRespTimeCheckPoint
    number    平均响应时间检查点
  result.detail.performance.averageRespTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.performance.avgNetworkTraffic
    number    平均带宽
  result.detail.performance.avgRecBytes
    number    平均下行带宽
  result.detail.performance.avgRecBytesCheckPoint
    number    平均下行带宽检查点
  result.detail.performance.avgRecBytesCheckRes
    boolean    平均下行带宽检查结果
  result.detail.performance.avgSentBytes
    number    平均上行带宽
  result.detail.performance.avgSentBytesCheckPoint
    number    平均上行带宽检查点
  result.detail.performance.avgSentBytesCheckRes
    boolean    平均上行带宽检查结果
  result.detail.performance.avgTranRespTime
    number    事务平均响应时间
  result.detail.performance.avgTranRespTimeCheckPoint
    number    事务平均响应时间检查点
  result.detail.performance.avgTranRespTimeCheckRes
    boolean    事务平均响应时间检查结果
  result.detail.performance.awId
    string    请求id
  result.detail.performance.caseUri
    string    用例Uri
  result.detail.performance.checkpointResult
    boolean    所有检查点结果的汇总结果
  result.detail.performance.cpuUsage
    number    cpu最大使用率
  result.detail.performance.cpuUsageAvg
    number    cpu平均使用率
  result.detail.performance.cpuUsageAvgCheckPoint
    number    cpu平均使用率检查点
  result.detail.performance.cpuUsageAvgCheckRes
    boolean    cpu平均使用率检查结果
  result.detail.performance.cpuUsageCheckPoint
    number    cpu最大使用率检查点
  result.detail.performance.cpuUsageCheckRes
    boolean    cpu最大使用率检查结果
  result.detail.performance.createTime
    string    创建时间
  result.detail.performance.currentThreadNum
    integer    最大并发数
  result.detail.performance.datumType
    integer    数据类型(case/aw/transaction)
  result.detail.performance.dcsLatencyAvg
    number    dcs平均时延
  result.detail.performance.dcsLatencyAvgCheckPoint
    number    dcs平均时延检查点
  result.detail.performance.dcsLatencyAvgCheckRes
    boolean    dcs平均时延检查结果
  result.detail.performance.dcsLatencyMax
    number    dcs最大时延
  result.detail.performance.dcsLatencyMaxCheckPoint
    number    dcs最大时延检查点·
  result.detail.performance.dcsLatencyMaxCheckRes
    boolean    dcs最大时延检查结果
  result.detail.performance.dcsLatencyMin
    number    dcs最小时延
  result.detail.performance.dcsLatencyMinCheckPoint
    number    dcs最小时延检查点
  result.detail.performance.dcsLatencyMinCheckRes
    boolean    dcs最小时延检查结果
  result.detail.performance.detailId
    string    用例/aw/事务在数据库中dc_case_aw表的主键ID
  result.detail.performance.diskRead
    number    磁盘最大读取速度
  result.detail.performance.diskReadAvg
    number    磁盘平均读取速度
  result.detail.performance.diskReadAvgCheckPoint
    number    磁盘平均读取速度检查点
  result.detail.performance.diskReadAvgCheckRes
    boolean    磁盘平均读取速度检查结果
  result.detail.performance.diskReadCheckPoint
    number    磁盘最大读取速度检查点
  result.detail.performance.diskReadCheckRes
    boolean    磁盘最大读取速度检查结果
  result.detail.performance.diskUsage
    number    磁盘最大使用率
  result.detail.performance.diskUsageAvg
    number    磁盘平均使用率
  result.detail.performance.diskUsageAvgCheckPoint
    number    磁盘平均使用率检查点
  result.detail.performance.diskUsageAvgCheckRes
    boolean    磁盘平均使用率检查结果
  result.detail.performance.diskUsageCheckPoint
    number    磁盘最大使用率检查点
  result.detail.performance.diskUsageCheckRes
    boolean    磁盘最大使用率检查结果
  result.detail.performance.diskWrite
    number    磁盘最大写入速度
  result.detail.performance.diskWriteAvg
    number    磁盘平均写入速度
  result.detail.performance.diskWriteAvgCheckPoint
    number    磁盘平均写入速度检查点
  result.detail.performance.diskWriteAvgCheckRes
    boolean    磁盘平均写入速度检查结果
  result.detail.performance.diskWriteCheckPoint
    number    磁盘最大写入速度检查点
  result.detail.performance.diskWriteCheckRes
    boolean    磁盘最大写入速度检查结果
  result.detail.performance.duration
    integer    运行时长
  result.detail.performance.endTime
    string    结束时间
  result.detail.performance.errorCount
    integer    错误数
  result.detail.performance.errorEventsCount
    integer    错误事件数
  result.detail.performance.failedAssert
    integer    断言失败数
  result.detail.performance.failedOthers
    integer    其他失败数
  result.detail.performance.failedParsed
    integer    解析失败数
  result.detail.performance.failedReason
    string    失败原因
  result.detail.performance.failedRefused
    integer    连接拒绝失败数
  result.detail.performance.failedTimeout
    integer    连接超时失败数
  result.detail.performance.id
    string    用例在数据库中dc_testcase表的主键id
  result.detail.performance.isAW
    boolean    是否是aw
  result.detail.performance.iterationUri
    string    迭代uri
  result.detail.performance.kpiMonitor
    string    来源于设计服务的监控数据
  result.detail.performance.max
    integer    最大响应时间
  result.detail.performance.maxAvgTime
    number    平均响应时间
  result.detail.performance.maxAvgTimeCheckPoint
    number    平均响应时间检查点
  result.detail.performance.maxAvgTimeCheckRes
    boolean    平均响应时间检查结果
  result.detail.performance.maxNetworkTraffic
    integer    流量峰值
  result.detail.performance.maxRecBytes
    integer    最大下行带宽
  result.detail.performance.maxRecBytesCheckPoint
    number    最大下行带宽检查点
  result.detail.performance.maxRecBytesCheckRes
    boolean    最大下行带宽检查结果
  result.detail.performance.maxRespTime
    integer    最大响应时间
  result.detail.performance.maxRespTimeCheckPoint
    number    最大响应时间检查点
  result.detail.performance.maxRespTimeCheckRes
    boolean    最大响应时间检查结果
  result.detail.performance.maxRps
    integer    最大RPS
  result.detail.performance.maxSentBytes
    integer    最大上行带宽
  result.detail.performance.maxSentBytesCheckPoint
    number    最大上行带宽检查点
  result.detail.performance.maxSentBytesCheckRes
    boolean    最大上行带宽检查结果
  result.detail.performance.maxSuccessRate
    number    最大成功率
  result.detail.performance.maxSuccessRateCheckRes
    boolean    最大成功率检查结果
  result.detail.performance.maxThreadNum
    number    最大线程数
  result.detail.performance.maxThreadNumCheckPoint
    number    最大线程数检查点
  result.detail.performance.maxThreadNumCheckRes
    boolean    最大线程数检查结果
  result.detail.performance.maxTps
    number    最大TPS
  result.detail.performance.maxTpsCheckPoint
    number    最大TPS检查点
  result.detail.performance.maxTpsCheckRes
    boolean    最大TPS检查结果
  result.detail.performance.maxTranRespTime
    number    最大事务响应时间
  result.detail.performance.maxTranRespTimeCheckPoint
    number    最大事务响应时间检查点
  result.detail.performance.maxTranRespTimeCheckRes
    boolean    最大事务响应时间检查结果
  result.detail.performance.memoryUsage
    number    最大内存使用率
  result.detail.performance.memoryUsageAvg
    number    平均内存使用率
  result.detail.performance.memoryUsageAvgCheckPoint
    number    平均内存使用率检查点
  result.detail.performance.memoryUsageAvgCheckRes
    boolean    平均内存使用率检查结果
  result.detail.performance.memoryUsageCheckPoint
    number    最大内存使用率检查点
  result.detail.performance.memoryUsageCheckRes
    boolean    最大内存使用率检查结果
  result.detail.performance.min
    integer    最小响应时间
  result.detail.performance.minNetworkTraffic
    integer    流量谷值
  result.detail.performance.mode
    string    压力模式
  result.detail.performance.monitorPeakTime
    number    监控峰值时间
  result.detail.performance.monitorPeakTimeCheckPoint
    number    监控峰值时间检查点
  result.detail.performance.monitorPeakTimeCheckRes
    boolean    监控峰值时间检查结果
  result.detail.performance.monitorResult
    number    监控结果
  result.detail.performance.monitorResultCheckPoint
    number    监控结果检查点
  result.detail.performance.monitorResultCheckRes
    boolean    监控结果检查结果
  result.detail.performance.name
    string    用例/aw/事务名
  result.detail.performance.networkRead
    number    网络最大接收数据速度
  result.detail.performance.networkReadAvg
    number    网络平均接收数据速度
  result.detail.performance.networkReadAvgCheckPoint
    number    网络平均接收数据速度检查点
  result.detail.performance.networkReadAvgCheckRes
    boolean    网络平均接收数据速度检查结果
  result.detail.performance.networkReadCheckPoint
    number    网络最大接收数据速度检查点
  result.detail.performance.networkReadCheckRes
    boolean    网络最大接收数据速度检查结果
  result.detail.performance.networkWrite
    number    网络最大写入数据速度
  result.detail.performance.networkWriteAvg
    number    网络平均写入数据速度
  result.detail.performance.networkWriteAvgCheckPoint
    number    网络平均写入数据速度检查点
  result.detail.performance.networkWriteAvgCheckRes
    boolean    网络平均写入数据速度检查结果
  result.detail.performance.networkWriteCheckPoint
    number    网络最大写入数据速度检查点
  result.detail.performance.networkWriteCheckRes
    boolean    网络最大写入数据速度检查结果
  result.detail.performance.peakLoadStatus
    number    峰值负载状态
  result.detail.performance.peakLoadStatusCheckPoint
    number    峰值负载状态检查点
  result.detail.performance.peakLoadStatusCheckRes
    boolean    峰值负载状态检查结果
  result.detail.performance.peakMetric.vuser
    integer    虚拟用户数
  result.detail.performance.peakMetric.rps
    number    每秒事务数
  result.detail.performance.peakMetric.avgRT
    number    平均响应时间
  result.detail.performance.peakMetric.successRate
    number    成功率
  result.detail.performance.peakMetric.peakTime
    string    峰值时间
  result.detail.performance.projectId
    string    工程ID
  result.detail.performance.protocols.[N]
    array<string>    协议
  result.detail.performance.requests
    integer    请求数
  result.detail.performance.result
    integer    用例结果
  result.detail.performance.resultLog
    string    用例结果日志
  result.detail.performance.round
    integer    执行轮次
  result.detail.performance.saveAllData
    boolean    是否存储全量数据到CSS
  result.detail.performance.serviceId
    string    服务ID
  result.detail.performance.stage
    integer    阶段
  result.detail.performance.startTime
    string    开始时间
  result.detail.performance.status
    integer    任务状态
  result.detail.performance.streamingMediaVo.streamingPlayTimes
    integer    流媒体播放次数(流媒体aw执行次数)
  result.detail.performance.streamingMediaVo.streamingErrorTimes
    integer    流媒体播放出现失败的次数(失败的流媒体aw次数)
  result.detail.performance.streamingMediaVo.streamingSuccessRate
    number    流媒体播放成功率
  result.detail.performance.streamingMediaVo.sentPacketsPerSecond
    number    每秒发送数据包大小
  result.detail.performance.streamingMediaVo.receivedPacketsPerSecond
    number    每秒接收数据包大小
  result.detail.performance.streamingMediaVo.recvPackets
    number    接收数据包大小
  result.detail.performance.streamingMediaVo.sendPackets
    number    发送数据包大小
  result.detail.performance.streamingMediaVo.audioSentBytes
    number    音频发送字节大小
  result.detail.performance.streamingMediaVo.audioRecBytes
    number    音频接收字节大小
  result.detail.performance.streamingMediaVo.videoSentBytes
    number    视频发送字节大小
  result.detail.performance.streamingMediaVo.videoRecBytes
    number    视频接收字节大小
  result.detail.performance.streamingMediaVo.sumRecvKeyFrameDelay
    number    接收关键帧延迟之和
  result.detail.performance.streamingMediaVo.avgRecvKeyFrameDelay
    number    平均接收关键帧延迟
  result.detail.performance.streamingMediaVo.minRecvKeyFrameDelay
    number    最小接收关键帧延迟
  result.detail.performance.streamingMediaVo.maxRecvKeyFrameDelay
    number    最大接收关键帧延迟
  result.detail.performance.streamingMediaVo.sumSendKeyFrameDelay
    number    发送关键帧延迟之和
  result.detail.performance.streamingMediaVo.avgSendKeyFrameDelay
    number    平均发送关键帧延迟
  result.detail.performance.streamingMediaVo.minSendKeyFrameDelay
    number    最小发送关键帧延迟
  result.detail.performance.streamingMediaVo.maxSendKeyFrameDelay
    number    最大发送关键帧延迟
  result.detail.performance.streamingMediaVo.keyFrameSendCnt
    number    关键帧发送次数
  result.detail.performance.streamingMediaVo.keyFrameReceiveCnt
    number    关键帧接收次数
  result.detail.performance.streamingMediaVo.tcpConnectFailed
    number    TCP连接失败数
  result.detail.performance.streamingMediaVo.handShakeFailed
    number    握手失败数
  result.detail.performance.streamingMediaVo.rtmpConnectFailed
    number    RTMP连接失败数
  result.detail.performance.streamingMediaVo.createStreamFailed
    number    创建流失败数
  result.detail.performance.streamingMediaVo.playFailed
    number    播放失败数
  result.detail.performance.streamingMediaVo.publishFailed
    number    发布失败数
  result.detail.performance.streamingMediaVo.retryFailed
    number    重试失败数
  result.detail.performance.streamingMediaVo.parseFileFailed
    number    解析文件失败数
  result.detail.performance.streamingMediaVo.illegalUrlFailed
    number    非法URL失败数
  result.detail.performance.streamingMediaVo.illegalFlvHeaderFailed
    number    非法FLV Header失败数
  result.detail.performance.streamingMediaVo.httpTimeoutFailed
    number    HTTP连接超时数
  result.detail.performance.streamingMediaVo.parseFlvFileFailed
    number    解析FLV文件失败数
  result.detail.performance.streamingMediaVo.unknownFailed
    number    未知错误数
  result.detail.performance.successCount
    integer    成功数
  result.detail.performance.successRate
    integer    成功率
  result.detail.performance.successRateCheckPoint
    number    成功率检查点
  result.detail.performance.successRateCheckRes
    boolean    成功率检查结果
  result.detail.performance.sum1xx
    integer    1XX响应码数量
  result.detail.performance.sum2xx
    integer    2XX响应码数量
  result.detail.performance.sum3xx
    integer    3XX响应码数量
  result.detail.performance.sum4xx
    integer    4XX响应码数量
  result.detail.performance.sum5xx
    integer    5XX响应码数量
  result.detail.performance.taskId
    string    任务ID
  result.detail.performance.taskName
    string    任务名
  result.detail.performance.taskProjectId
    string    任务项目ID
  result.detail.performance.taskStatus
    integer    任务状态
  result.detail.performance.testCaseUri
    string    用例基线uri
  result.detail.performance.tp50
    integer    TP50
  result.detail.performance.tp50CheckPoint
    number    TP50检查点
  result.detail.performance.tp50CheckRes
    boolean    TP50检查结果
  result.detail.performance.tp75
    integer    TP75
  result.detail.performance.tp75CheckPoint
    number    TP75检查点
  result.detail.performance.tp75CheckRes
    boolean    TP75检查结果
  result.detail.performance.tp85
    integer    TP85
  result.detail.performance.tp85CheckPoint
    number    TP85检查点
  result.detail.performance.tp85CheckRes
    boolean    TP85检查结果
  result.detail.performance.tp90
    integer    TP90
  result.detail.performance.tp90CheckPoint
    number    TP90检查点
  result.detail.performance.tp90CheckRes
    boolean    TP90检查结果
  result.detail.performance.tp95
    integer    TP95
  result.detail.performance.tp95CheckPoint
    number    TP95检查点
  result.detail.performance.tp95CheckRes
    boolean    TP95检查结果
  result.detail.performance.tp99
    integer    TP99
  result.detail.performance.tp999
    integer    TP99.9
  result.detail.performance.tp9999
    integer    TP99.99
  result.detail.performance.tp9999CheckPoint
    number    TP99.99检查点
  result.detail.performance.tp9999CheckRes
    boolean    TP99.99检查结果
  result.detail.performance.tp999CheckPoint
    number    TP99.9检查点
  result.detail.performance.tp999CheckRes
    boolean    TP99.9检查结果
  result.detail.performance.tp99CheckPoint
    number    TP99检查点
  result.detail.performance.tp99CheckRes
    boolean    TP99检查结果
  result.detail.performance.tps
    number    TPS
  result.detail.performance.tpsCheckPoint
    number    TPS检查点
  result.detail.performance.tpsCheckRes
    boolean    TPS检查结果
  result.detail.performance.tranTPS
    number    平均TPS
  result.detail.performance.tranTPSCheckPoint
    number    平均TPS检查点
  result.detail.performance.tranTPSCheckRes
    boolean    平均TPS检查结果
  result.detail.performance.transactionId
    string    事务ID
  result.detail.performance.transactionSuccess
    number    事务成功数
  result.detail.performance.transactions
    number    事务数
  result.detail.performance.transactionsCheckPoint
    number    事务数检查点
  result.detail.performance.transactionsCheckRes
    boolean    事务数检查结果
  result.detail.performance.updateTime
    string    更新时间
  result.detail.performance.url
    string    aw的http url
  result.detail.performance.userConcur
    integer    反应实时vuser数据
  result.detail.performance.versionUri
    string    分支uri
  result.err_message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "detail": {
      "customTransactions": [],
      "detailDatas": [
        {
          "MaxSuccessRateCheckPoint": null,
          "alias": null,
          "averageRespTime": 20,
          "averageRespTimeCheckPoint": null,
          "averageRespTimeCheckRes": true,
          "avgNetworkTraffic": 3.6771,
          "avgRecBytes": 97,
          "avgRecBytesCheckPoint": null,
          "avgRecBytesCheckRes": null,
          "avgSentBytes": 56,
          "avgSentBytesCheckPoint": null,
          "avgSentBytesCheckRes": null,
          "avgTranRespTime": null,
          "avgTranRespTimeCheckPoint": null,
          "avgTranRespTimeCheckRes": null,
          "awId": null,
          "caseUri": "83822",
          "checkpointResult": true,
          "cpuUsage": null,
          "cpuUsageAvg": null,
          "cpuUsageAvgCheckPoint": null,
          "cpuUsageAvgCheckRes": null,
          "cpuUsageCheckPoint": null,
          "cpuUsageCheckRes": null,
          "createTime": "2023-05-04T17:42:41+08:00",
          "currentThreadNum": 1,
          "datumType": 0,
          "dcsLatencyAvg": null,
          "dcsLatencyAvgCheckPoint": null,
          "dcsLatencyAvgCheckRes": null,
          "dcsLatencyMax": null,
          "dcsLatencyMaxCheckPoint": null,
          "dcsLatencyMaxCheckRes": null,
          "dcsLatencyMin": null,
          "dcsLatencyMinCheckPoint": null,
          "dcsLatencyMinCheckRes": null,
          "detailId": "7053155905635909633",
          "diskRead": null,
          "diskReadAvg": null,
          "diskReadAvgCheckPoint": null,
          "diskReadAvgCheckRes": null,
          "diskReadCheckPoint": null,
          "diskReadCheckRes": null,
          "diskUsage": null,
          "diskUsageAvg": null,
          "diskUsageAvgCheckPoint": null,
          "diskUsageAvgCheckRes": null,
          "diskUsageCheckPoint": null,
          "diskUsageCheckRes": null,
          "diskWrite": null,
          "diskWriteAvg": null,
          "diskWriteAvgCheckPoint": null,
          "diskWriteAvgCheckRes": null,
          "diskWriteCheckPoint": null,
          "diskWriteCheckRes": null,
          "duration": 59,
          "endTime": "2023-05-04T17:43:56+08:00",
          "errorCount": 0,
          "errorEventsCount": 0,
          "failedAssert": 0,
          "failedOthers": 0,
          "failedParsed": 0,
          "failedReason": null,
          "failedRefused": 0,
          "failedTimeout": 0,
          "id": "5209015",
          "isAW": true,
          "iterationUri": "BaseLine",
          "kpiMonitor": null,
          "max": 25,
          "maxAvgTime": null,
          "maxAvgTimeCheckPoint": null,
          "maxAvgTimeCheckRes": null,
          "maxNetworkTraffic": 3825,
          "maxRecBytes": 2425,
          "maxRecBytesCheckPoint": null,
          "maxRecBytesCheckRes": null,
          "maxRespTime": 25,
          "maxRespTimeCheckPoint": null,
          "maxRespTimeCheckRes": true,
          "maxRps": 25,
          "maxSentBytes": 1400,
          "maxSentBytesCheckPoint": null,
          "maxSentBytesCheckRes": null,
          "maxSuccessRate": null,
          "maxSuccessRateCheckRes": null,
          "maxThreadNum": null,
          "maxThreadNumCheckPoint": null,
          "maxThreadNumCheckRes": null,
          "maxTps": null,
          "maxTpsCheckPoint": null,
          "maxTpsCheckRes": null,
          "maxTranRespTime": null,
          "maxTranRespTimeCheckPoint": null,
          "maxTranRespTimeCheckRes": null,
          "memoryUsage": null,
          "memoryUsageAvg": null,
          "memoryUsageAvgCheckPoint": null,
          "memoryUsageAvgCheckRes": null,
          "memoryUsageCheckPoint": null,
          "memoryUsageCheckRes": null,
          "min": 20,
          "minNetworkTraffic": 0,
          "mode": "concurrency_mode",
          "monitorPeakTime": null,
          "monitorPeakTimeCheckPoint": null,
          "monitorPeakTimeCheckRes": null,
          "monitorResult": null,
          "monitorResultCheckPoint": null,
          "monitorResultCheckRes": null,
          "name": "Msg-74326",
          "networkRead": null,
          "networkReadAvg": null,
          "networkReadAvgCheckPoint": null,
          "networkReadAvgCheckRes": null,
          "networkReadCheckPoint": null,
          "networkReadCheckRes": null,
          "networkWrite": null,
          "networkWriteAvg": null,
          "networkWriteAvgCheckPoint": null,
          "networkWriteAvgCheckRes": null,
          "networkWriteCheckPoint": null,
          "networkWriteCheckRes": null,
          "peakLoadStatus": null,
          "peakLoadStatusCheckPoint": null,
          "peakLoadStatusCheckRes": null,
          "peakMetric": null,
          "projectId": "294869",
          "protocols": [
            "HTTPS"
          ],
          "requests": 1442,
          "result": 0,
          "resultLog": null,
          "round": 1,
          "saveAllData": null,
          "serviceId": "393862",
          "stage": 1,
          "startTime": "2023-05-04T17:42:57+08:00",
          "status": 15,
          "streamingMediaVo": null,
          "successCount": 1442,
          "successRate": 100,
          "successRateCheckPoint": null,
          "successRateCheckRes": true,
          "sum1xx": 0,
          "sum2xx": 1442,
          "sum3xx": 0,
          "sum4xx": 0,
          "sum5xx": 0,
          "taskId": "az-4-69826_1",
          "taskName": null,
          "taskProjectId": "az-4-69826",
          "taskStatus": 6,
          "testCaseUri": "448401",
          "tp50": 20,
          "tp50CheckPoint": null,
          "tp50CheckRes": true,
          "tp75": 20,
          "tp75CheckPoint": null,
          "tp75CheckRes": true,
          "tp85": 20,
          "tp85CheckPoint": null,
          "tp85CheckRes": true,
          "tp90": 20,
          "tp90CheckPoint": null,
          "tp90CheckRes": true,
          "tp95": 20,
          "tp95CheckPoint": null,
          "tp95CheckRes": true,
          "tp99": 20,
          "tp999": 21,
          "tp9999": 25,
          "tp9999CheckPoint": null,
          "tp9999CheckRes": true,
          "tp999CheckPoint": null,
          "tp999CheckRes": true,
          "tp99CheckPoint": null,
          "tp99CheckRes": true,
          "tps": 24.03,
          "tpsCheckPoint": null,
          "tpsCheckRes": true,
          "tranTPS": null,
          "tranTPSCheckPoint": null,
          "tranTPSCheckRes": null,
          "transactionId": "",
          "transactionSuccess": null,
          "transactions": null,
          "transactionsCheckPoint": null,
          "transactionsCheckRes": null,
          "updateTime": "2023-05-04T17:44:15+08:00",
          "url": "https://100.93.1.72:8443/goserver/reflect?token=xxxx",
          "userConcur": 1,
          "versionUri": null
        },
        {
          "MaxSuccessRateCheckPoint": null,
          "alias": null,
          "averageRespTime": 20,
          "averageRespTimeCheckPoint": null,
          "averageRespTimeCheckRes": true,
          "avgNetworkTraffic": 3.6771,
          "avgRecBytes": 97,
          "avgRecBytesCheckPoint": null,
          "avgRecBytesCheckRes": null,
          "avgSentBytes": 56,
          "avgSentBytesCheckPoint": null,
          "avgSentBytesCheckRes": null,
          "avgTranRespTime": null,
          "avgTranRespTimeCheckPoint": null,
          "avgTranRespTimeCheckRes": null,
          "awId": null,
          "caseUri": "83822",
          "checkpointResult": true,
          "cpuUsage": null,
          "cpuUsageAvg": null,
          "cpuUsageAvgCheckPoint": null,
          "cpuUsageAvgCheckRes": null,
          "cpuUsageCheckPoint": null,
          "cpuUsageCheckRes": null,
          "createTime": "2023-05-04T17:42:41+08:00",
          "currentThreadNum": 1,
          "datumType": 0,
          "dcsLatencyAvg": null,
          "dcsLatencyAvgCheckPoint": null,
          "dcsLatencyAvgCheckRes": null,
          "dcsLatencyMax": null,
          "dcsLatencyMaxCheckPoint": null,
          "dcsLatencyMaxCheckRes": null,
          "dcsLatencyMin": null,
          "dcsLatencyMinCheckPoint": null,
          "dcsLatencyMinCheckRes": null,
          "detailId": "7053155905635909634",
          "diskRead": null,
          "diskReadAvg": null,
          "diskReadAvgCheckPoint": null,
          "diskReadAvgCheckRes": null,
          "diskReadCheckPoint": null,
          "diskReadCheckRes": null,
          "diskUsage": null,
          "diskUsageAvg": null,
          "diskUsageAvgCheckPoint": null,
          "diskUsageAvgCheckRes": null,
          "diskUsageCheckPoint": null,
          "diskUsageCheckRes": null,
          "diskWrite": null,
          "diskWriteAvg": null,
          "diskWriteAvgCheckPoint": null,
          "diskWriteAvgCheckRes": null,
          "diskWriteCheckPoint": null,
          "diskWriteCheckRes": null,
          "duration": 60,
          "endTime": "2023-05-04T17:43:57+08:00",
          "errorCount": 0,
          "errorEventsCount": 0,
          "failedAssert": 0,
          "failedOthers": 0,
          "failedParsed": 0,
          "failedReason": null,
          "failedRefused": 0,
          "failedTimeout": 0,
          "id": "5209015",
          "isAW": true,
          "iterationUri": "BaseLine",
          "kpiMonitor": null,
          "max": 21,
          "maxAvgTime": null,
          "maxAvgTimeCheckPoint": null,
          "maxAvgTimeCheckRes": null,
          "maxNetworkTraffic": 3825,
          "maxRecBytes": 2425,
          "maxRecBytesCheckPoint": null,
          "maxRecBytesCheckRes": null,
          "maxRespTime": 21,
          "maxRespTimeCheckPoint": null,
          "maxRespTimeCheckRes": true,
          "maxRps": 25,
          "maxSentBytes": 1400,
          "maxSentBytesCheckPoint": null,
          "maxSentBytesCheckRes": null,
          "maxSuccessRate": null,
          "maxSuccessRateCheckRes": null,
          "maxThreadNum": null,
          "maxThreadNumCheckPoint": null,
          "maxThreadNumCheckRes": null,
          "maxTps": null,
          "maxTpsCheckPoint": null,
          "maxTpsCheckRes": null,
          "maxTranRespTime": null,
          "maxTranRespTimeCheckPoint": null,
          "maxTranRespTimeCheckRes": null,
          "memoryUsage": null,
          "memoryUsageAvg": null,
          "memoryUsageAvgCheckPoint": null,
          "memoryUsageAvgCheckRes": null,
          "memoryUsageCheckPoint": null,
          "memoryUsageCheckRes": null,
          "min": 20,
          "minNetworkTraffic": 0,
          "mode": "concurrency_mode",
          "monitorPeakTime": null,
          "monitorPeakTimeCheckPoint": null,
          "monitorPeakTimeCheckRes": null,
          "monitorResult": null,
          "monitorResultCheckPoint": null,
          "monitorResultCheckRes": null,
          "name": "请求示例",
          "networkRead": null,
          "networkReadAvg": null,
          "networkReadAvgCheckPoint": null,
          "networkReadAvgCheckRes": null,
          "networkReadCheckPoint": null,
          "networkReadCheckRes": null,
          "networkWrite": null,
          "networkWriteAvg": null,
          "networkWriteAvgCheckPoint": null,
          "networkWriteAvgCheckRes": null,
          "networkWriteCheckPoint": null,
          "networkWriteCheckRes": null,
          "peakLoadStatus": null,
          "peakLoadStatusCheckPoint": null,
          "peakLoadStatusCheckRes": null,
          "peakMetric": null,
          "projectId": "294869",
          "protocols": [
            "HTTPS"
          ],
          "requests": 1442,
          "result": 0,
          "resultLog": null,
          "round": 1,
          "saveAllData": null,
          "serviceId": "393862",
          "stage": 1,
          "startTime": "2023-05-04T17:42:57+08:00",
          "status": 15,
          "streamingMediaVo": null,
          "successCount": 1442,
          "successRate": 100,
          "successRateCheckPoint": null,
          "successRateCheckRes": true,
          "sum1xx": 0,
          "sum2xx": 1442,
          "sum3xx": 0,
          "sum4xx": 0,
          "sum5xx": 0,
          "taskId": "az-4-69826_1",
          "taskName": null,
          "taskProjectId": "az-4-69826",
          "taskStatus": 6,
          "testCaseUri": "448401",
          "tp50": 20,
          "tp50CheckPoint": null,
          "tp50CheckRes": true,
          "tp75": 20,
          "tp75CheckPoint": null,
          "tp75CheckRes": true,
          "tp85": 20,
          "tp85CheckPoint": null,
          "tp85CheckRes": true,
          "tp90": 20,
          "tp90CheckPoint": null,
          "tp90CheckRes": true,
          "tp95": 20,
          "tp95CheckPoint": null,
          "tp95CheckRes": true,
          "tp99": 20,
          "tp999": 21,
          "tp9999": 21,
          "tp9999CheckPoint": null,
          "tp9999CheckRes": true,
          "tp999CheckPoint": null,
          "tp999CheckRes": true,
          "tp99CheckPoint": null,
          "tp99CheckRes": true,
          "tps": 23.64,
          "tpsCheckPoint": null,
          "tpsCheckRes": true,
          "tranTPS": null,
          "tranTPSCheckPoint": null,
          "tranTPSCheckRes": null,
          "transactionId": "",
          "transactionSuccess": null,
          "transactions": null,
          "transactionsCheckPoint": null,
          "transactionsCheckRes": null,
          "updateTime": "2023-05-04T17:44:15+08:00",
          "url": "https://100.93.1.72:8443/goserver/reflect",
          "userConcur": 1,
          "versionUri": null
        }
      ],
      "performance": {
        "MaxSuccessRateCheckPoint": null,
        "alias": null,
        "averageRespTime": 20,
        "averageRespTimeCheckPoint": null,
        "averageRespTimeCheckRes": true,
        "avgNetworkTraffic": 7.3542,
        "avgRecBytes": 97,
        "avgRecBytesCheckPoint": null,
        "avgRecBytesCheckRes": null,
        "avgSentBytes": 56,
        "avgSentBytesCheckPoint": null,
        "avgSentBytesCheckRes": null,
        "avgTranRespTime": 40.01,
        "avgTranRespTimeCheckPoint": null,
        "avgTranRespTimeCheckRes": true,
        "awId": null,
        "caseUri": "83822",
        "checkpointResult": true,
        "cpuUsage": null,
        "cpuUsageAvg": null,
        "cpuUsageAvgCheckPoint": null,
        "cpuUsageAvgCheckRes": null,
        "cpuUsageCheckPoint": null,
        "cpuUsageCheckRes": null,
        "createTime": "2023-05-04T17:42:41+08:00",
        "currentThreadNum": 1,
        "datumType": 1,
        "dcsLatencyAvg": null,
        "dcsLatencyAvgCheckPoint": null,
        "dcsLatencyAvgCheckRes": null,
        "dcsLatencyMax": null,
        "dcsLatencyMaxCheckPoint": null,
        "dcsLatencyMaxCheckRes": null,
        "dcsLatencyMin": null,
        "dcsLatencyMinCheckPoint": null,
        "dcsLatencyMinCheckRes": null,
        "detailId": "7053155905635909632",
        "diskRead": null,
        "diskReadAvg": null,
        "diskReadAvgCheckPoint": null,
        "diskReadAvgCheckRes": null,
        "diskReadCheckPoint": null,
        "diskReadCheckRes": null,
        "diskUsage": null,
        "diskUsageAvg": null,
        "diskUsageAvgCheckPoint": null,
        "diskUsageAvgCheckRes": null,
        "diskUsageCheckPoint": null,
        "diskUsageCheckRes": null,
        "diskWrite": null,
        "diskWriteAvg": null,
        "diskWriteAvgCheckPoint": null,
        "diskWriteAvgCheckRes": null,
        "diskWriteCheckPoint": null,
        "diskWriteCheckRes": null,
        "duration": 60,
        "endTime": "2023-05-04T17:43:57+08:00",
        "errorCount": 0,
        "errorEventsCount": 0,
        "failedAssert": 0,
        "failedOthers": 0,
        "failedParsed": 0,
        "failedReason": null,
        "failedRefused": 0,
        "failedTimeout": 0,
        "id": "5209015",
        "isAW": false,
        "iterationUri": "BaseLine",
        "kpiMonitor": null,
        "max": 25,
        "maxAvgTime": null,
        "maxAvgTimeCheckPoint": null,
        "maxAvgTimeCheckRes": null,
        "maxNetworkTraffic": 7497,
        "maxRecBytes": 4753,
        "maxRecBytesCheckPoint": null,
        "maxRecBytesCheckRes": null,
        "maxRespTime": 25,
        "maxRespTimeCheckPoint": null,
        "maxRespTimeCheckRes": true,
        "maxRps": 49,
        "maxSentBytes": 2744,
        "maxSentBytesCheckPoint": null,
        "maxSentBytesCheckRes": null,
        "maxSuccessRate": null,
        "maxSuccessRateCheckRes": null,
        "maxThreadNum": null,
        "maxThreadNumCheckPoint": null,
        "maxThreadNumCheckRes": null,
        "maxTps": null,
        "maxTpsCheckPoint": null,
        "maxTpsCheckRes": null,
        "maxTranRespTime": 45,
        "maxTranRespTimeCheckPoint": null,
        "maxTranRespTimeCheckRes": true,
        "memoryUsage": null,
        "memoryUsageAvg": null,
        "memoryUsageAvgCheckPoint": null,
        "memoryUsageAvgCheckRes": null,
        "memoryUsageCheckPoint": null,
        "memoryUsageCheckRes": null,
        "min": 20,
        "minNetworkTraffic": 0,
        "mode": "concurrency_mode",
        "monitorPeakTime": null,
        "monitorPeakTimeCheckPoint": null,
        "monitorPeakTimeCheckRes": null,
        "monitorResult": null,
        "monitorResultCheckPoint": null,
        "monitorResultCheckRes": null,
        "name": "test-case",
        "networkRead": null,
        "networkReadAvg": null,
        "networkReadAvgCheckPoint": null,
        "networkReadAvgCheckRes": null,
        "networkReadCheckPoint": null,
        "networkReadCheckRes": null,
        "networkWrite": null,
        "networkWriteAvg": null,
        "networkWriteAvgCheckPoint": null,
        "networkWriteAvgCheckRes": null,
        "networkWriteCheckPoint": null,
        "networkWriteCheckRes": null,
        "peakLoadStatus": null,
        "peakLoadStatusCheckPoint": null,
        "peakLoadStatusCheckRes": null,
        "peakMetric": null,
        "projectId": "294869",
        "protocols": [
          "HTTPS"
        ],
        "requests": 2884,
        "result": 0,
        "resultLog": null,
        "round": 1,
        "saveAllData": null,
        "serviceId": "393862",
        "stage": 1,
        "startTime": "2023-05-04T17:42:57+08:00",
        "status": 15,
        "streamingMediaVo": null,
        "successCount": 2884,
        "successRate": 100,
        "successRateCheckPoint": null,
        "successRateCheckRes": true,
        "sum1xx": 0,
        "sum2xx": 2884,
        "sum3xx": 0,
        "sum4xx": 0,
        "sum5xx": 0,
        "taskId": "az-4-69826_1",
        "taskName": null,
        "taskProjectId": "az-4-69826",
        "taskStatus": 6,
        "testCaseUri": "448401",
        "tp50": 20,
        "tp50CheckPoint": null,
        "tp50CheckRes": true,
        "tp75": 20,
        "tp75CheckPoint": null,
        "tp75CheckRes": true,
        "tp85": 20,
        "tp85CheckPoint": null,
        "tp85CheckRes": true,
        "tp90": 20,
        "tp90CheckPoint": null,
        "tp90CheckRes": true,
        "tp95": 20,
        "tp95CheckPoint": null,
        "tp95CheckRes": true,
        "tp99": 20,
        "tp999": 21,
        "tp9999": 25,
        "tp9999CheckPoint": null,
        "tp9999CheckRes": true,
        "tp999CheckPoint": null,
        "tp999CheckRes": true,
        "tp99CheckPoint": null,
        "tp99CheckRes": true,
        "tps": 47.28,
        "tpsCheckPoint": null,
        "tpsCheckRes": true,
        "tranTPS": 23.64,
        "tranTPSCheckPoint": null,
        "tranTPSCheckRes": true,
        "transactionId": null,
        "transactionSuccess": 1442,
        "transactions": 1442,
        "transactionsCheckPoint": null,
        "transactionsCheckRes": null,
        "updateTime": "2023-05-04T17:44:15+08:00",
        "url": null,
        "userConcur": 1,
        "versionUri": null
      }
    },
    "err_message": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
