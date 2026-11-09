# UpdateTestsuiteInfoUsing

更新测试套

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v1/projects/{{service_id}}/testsuite/{{suite_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --suite_id
    required    string    path    任务id
  --alert_action
    optional    string    body    智能告警开关：0为置灰，1为可用
  --alert_config.[N].alertPeriodBegin
    optional    string    body    告警区间，开始时间
  --alert_config.[N].alertPeriodEnd
    optional    string    body    告警区间，开始时间
  --alert_config.[N].alert_expression.[N].expression_operator
    optional    string    body    表达式操作符
  --alert_config.[N].alert_expression.[N].metric_name
    optional    string    body    指标名称
  --alert_config.[N].alert_expression.[N].metric_operator
    optional    string    body    指标操作符
  --alert_config.[N].alert_expression.[N].metric_threshold
    optional    integer    body    指标阈值
  --alert_config.[N].blockAlert.alert_template.id
    optional    string    body    告警模板id
  --alert_config.[N].blockAlert.alert_template.name
    optional    string    body    告警模板名称
  --alert_config.[N].blockAlert.enable
    optional    string    body    阻塞告警开启 0关闭 1开启
  --alert_config.[N].blockAlert.waitingCount
    optional    integer    body    等待队列大于多少个开始阻塞
  --alert_config.[N].defaultAlertTemplate.id
    optional    string    body    告警模板id
  --alert_config.[N].defaultAlertTemplate.name
    optional    string    body    告警模板名称
  --alert_config.[N].enable
    optional    string    body    告警开启 0关闭 1开启
  --alert_config.[N].errorAlert.alert_template.id
    optional    string    body    告警模板id
  --alert_config.[N].errorAlert.alert_template.name
    optional    string    body    告警模板名称
  --alert_config.[N].errorAlert.enable
    optional    string    body    异常告警是否开启：0关闭，1开启，默认关闭
  --alert_config.[N].errorAlert.taskErrorPolicy.sameIpErrorTestCaseCount
    optional    integer    body    小网拨测：同一个ip异常的用例大于多少个告警
  --alert_config.[N].errorAlert.taskErrorPolicy.sameTestCaseErrorIpCount
    optional    string    body    小网拨测:同一用例在N个IP中异常，并且异常的用例个数达到M个告警
  --alert_config.[N].errorAlert.taskErrorPolicy.testCaseErrorCount
    optional    integer    body    任务中多少个用例异常告警
  --alert_config.[N].errorAlert.taskErrorPolicy.testCaseErrorRatio
    optional    integer    body    任务中多少百分比的用例异常告警
  --alert_config.[N].failedAlert.cloudAlarm.cloudServiceName
    optional    string    body    云服务名称
  --alert_config.[N].failedAlert.cloudAlarm.cloudServiceRegionId
    optional    string    body    云服务区域标识
  --alert_config.[N].failedAlert.cloudAlarm.cloudServiceSite
    optional    string    body    云服务站点：默认中国站
  --alert_config.[N].failedAlert.cloudAlarm.enable
    optional    string    body    是否开启CloudAlarm配置
  --alert_config.[N].failedAlert.cloudAlarm.level
    optional    string    body    告警级别
  --alert_config.[N].failedAlert.cloudAlarm.microServiceGroupName
    optional    string    body    微服务组名称
  --alert_config.[N].failedAlert.cloudAlarm.microServiceName
    optional    string    body    微服务名称
  --alert_config.[N].failedAlert.taskPolicy.failed_times
    optional    integer    body    任务连续失败N次告警
  --alert_config.[N].failedAlert.taskPolicy.sameIpFailedTestCaseCount
    optional    integer    body    小网拨测：同一个ip失败的用例大于多少个告警
  --alert_config.[N].failedAlert.taskPolicy.sameTestCaseFailedIpCount
    optional    string    body    小网拨测:同一用例在N个IP中失败，并且失败的用例个数达到M个
  --alert_config.[N].failedAlert.taskPolicy.testCaseFailedCount
    optional    integer    body    任务中多少个用例失败告警
  --alert_config.[N].failedAlert.taskPolicy.testCaseFailedRatio
    optional    integer    body    任务中多少百分比的用例失败告警
  --alert_config.[N].failedAlert.testCasePolicy.failed_times
    optional    integer    body    单用例失败多少次告警
  --alert_config.[N].failedAlert.testCasePolicy.retryTimes
    optional    integer    body    单用例重试多少次后告警
  --alert_config.[N].failedAlert.wiseEye.enable
    optional    string    body    是否开启云眼告警配置
  --alert_config.[N].failedAlert.wiseEye.level
    optional    string    body    云眼告警级别
  --alert_config.[N].failedAlert.wiseEye.region_key
    optional    string    body    云眼告警区域，目前取值有：china（中国区），asiaAfricaLatin（亚非拉），europe（欧洲）
  --alert_config.[N].failedAlert.wiseEye.scope_id
    optional    string    body    云眼告警id，对应云眼信息中的name
  --alert_config.[N].failedAlert.wiseEye.scope_name
    optional    string    body    云眼告警范围，对应云眼信息中的label
  --alert_config.[N].recoverNoticeEnable
    optional    string    body    告警恢复通知开关 0关闭 1开启
  --alert_config.[N].restrainAlertEnable
    optional    string    body    告警收敛开关 0关闭 1开启
  --alert_config.[N].resumeAlertTime
    optional    string    body    智能告警 指定时间后发送恢复告警
  --alert_config.[N].resume_alert_num
    optional    integer    body    智能告警 成功多少次后发送恢复告警
  --alert_config.[N].timeoutAlert.alert_template.id
    optional    string    body    告警模板id
  --alert_config.[N].timeoutAlert.alert_template.name
    optional    string    body    告警模板名称
  --alert_config.[N].timeoutAlert.enable
    optional    string    body    超时告警开启 0关闭 1开启
  --alert_config.[N].timeoutAlert.task_timeout_policy.sameIpTimeoutTestCaseCount
    optional    integer    body    小网拨测：同一个ip超时的用例大于多少个告警
  --alert_config.[N].timeoutAlert.task_timeout_policy.sameTestCaseTimeoutIpCount
    optional    string    body    小网拨测:同一用例在N个IP中超时，并且超时的用例个数达到M个告警
  --alert_config.[N].timeoutAlert.task_timeout_policy.testCaseTimeoutCount
    optional    integer    body    任务中多少个用例超时告警
  --alert_config.[N].timeoutAlert.task_timeout_policy.testCaseTimeoutRatio
    optional    integer    body    任务中多少百分比的用例超时告警
  --alert_config.[N].timeoutAlert.task_timeout_policy.timeoutTimes
    optional    integer    body    任务连续超时告警
  --alert_config.[N].timeoutAlert.testCaseTimeoutPolicy.timeoutTimes
    optional    integer    body    用例超时多少次告警
  --alert_config.[N].timeoutAlert.timeoutRetryTimes
    optional    integer    body    超时重试次数
  --alert_config.[N].timeoutAlertV4.alert_template.id
    optional    string    body    告警模板id
  --alert_config.[N].timeoutAlertV4.alert_template.name
    optional    string    body    告警模板名称
  --alert_config.[N].timeoutAlertV4.enable
    optional    string    body    超时告警开启 0关闭 1开启
  --alert_config.[N].timeoutAlertV4.task_timeout_policy.sameIpTimeoutTestCaseCount
    optional    integer    body    小网拨测：同一个ip超时的用例大于多少个告警
  --alert_config.[N].timeoutAlertV4.task_timeout_policy.sameTestCaseTimeoutIpCount
    optional    string    body    小网拨测:同一用例在N个IP中超时，并且超时的用例个数达到M个告警
  --alert_config.[N].timeoutAlertV4.task_timeout_policy.testCaseTimeoutCount
    optional    integer    body    任务中多少个用例超时告警
  --alert_config.[N].timeoutAlertV4.task_timeout_policy.testCaseTimeoutRatio
    optional    integer    body    任务中多少百分比的用例超时告警
  --alert_config.[N].timeoutAlertV4.task_timeout_policy.timeoutTimes
    optional    integer    body    任务连续超时告警
  --alert_config.[N].timeoutAlertV4.testCaseTimeoutPolicy.timeoutTimes
    optional    integer    body    用例超时多少次告警
  --alert_config.[N].timeoutAlertV4.timeoutRetryTimes
    optional    integer    body    超时重试次数
  --build_products.[N].name
    optional    string    body    构建产物名称
  --build_products.[N].url
    optional    string    body    构建产物地址
  --case_package_env_name
    optional    string    body    用例环境参数
  --case_package_id
    optional    string    body    用例包ID
  --case_package_name
    optional    string    body    用例包名
  --case_total
    optional    integer    body    用例总数
  --client_type
    optional    string    body    客户端类型，deviceTest使用
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].caseType
    optional    integer    body    tmss用例类型
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].case_id
    optional    string    body    用例id
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].is_forbidden
    optional    integer    body    是否未禁用，1为未禁用，0为已禁用
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].owner.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].owner.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].result.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].result.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].scriptUrl
    optional    string    body    用例脚本路径
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].status.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].status.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].testCaseName
    optional    string    body    用例名称
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].testCaseNumber
    optional    string    body    用例编号
  --cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].tmssVersionUri
    optional    string    body    tmss版本地址
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].caseType
    optional    integer    body    tmss用例类型
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].case_id
    optional    string    body    用例id
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].is_forbidden
    optional    integer    body    是否未禁用，1为未禁用，0为已禁用
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].owner.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].owner.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].result.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].result.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].scriptUrl
    optional    string    body    用例脚本路径
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].status.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].status.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].testCaseName
    optional    string    body    用例名称
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].testCaseNumber
    optional    string    body    用例编号
  --cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].tmssVersionUri
    optional    string    body    tmss版本地址
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].caseType
    optional    integer    body    tmss用例类型
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].case_id
    optional    string    body    用例id
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].is_forbidden
    optional    integer    body    是否未禁用，1为未禁用，0为已禁用
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].owner.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].owner.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].result.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].result.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].scriptUrl
    optional    string    body    用例脚本路径
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].status.id
    optional    string    body    id
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].status.name
    optional    string    body    id对应的名称
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].testCaseName
    optional    string    body    用例名称
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].testCaseNumber
    optional    string    body    用例编号
  --cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].tmssVersionUri
    optional    string    body    tmss版本地址
  --cloudTestSuite_basicInfo.create_time
    optional    string    body    创建时间
  --cloudTestSuite_basicInfo.create_user
    optional    string    body    创建人
  --cloudTestSuite_basicInfo.create_user_id
    optional    string    body    创建人ID
  --cloudTestSuite_basicInfo.description
    optional    string    body    描述信息
  --cloudTestSuite_basicInfo.doc_type
    optional    integer    body    数据类型：0为测试套，1为文件夹，cloudTest前台传入
  --cloudTestSuite_basicInfo.execute_status
    optional    integer    body    测试套状态
  --cloudTestSuite_basicInfo.execute_times
    optional    integer    body    执行总次数
  --cloudTestSuite_basicInfo.execute_type
    optional    integer    body    执行类型：0为冒烟测试，1为定时执行
  --cloudTestSuite_basicInfo.execute_way
    optional    string    body    执行方式：1为串行，2为并行，与echo的executeModel字段相同
  --cloudTestSuite_basicInfo.expiration_status
    optional    integer    body    测试套超期状态
  --cloudTestSuite_basicInfo.extParam
    optional    string    body    参数配置
  --cloudTestSuite_basicInfo.id
    optional    string    body    唯一ID，主键
  --cloudTestSuite_basicInfo.iterator_version_uri
    optional    string    body    测试计划Uri，TMSS需要此值
  --cloudTestSuite_basicInfo.moduleId
    optional    string    body    模块Id
  --cloudTestSuite_basicInfo.moduleName
    optional    string    body    模块名称
  --cloudTestSuite_basicInfo.name
    optional    string    body    测试套名称，与echo的name字段相同
  --cloudTestSuite_basicInfo.nodeId
    optional    string    body    目录Id
  --cloudTestSuite_basicInfo.ownerId
    optional    string    body    处理者ID
  --cloudTestSuite_basicInfo.planId
    optional    string    body    测试计划id，可为空
  --cloudTestSuite_basicInfo.plan_end_timestamp
    optional    integer    body    计划结束时间
  --cloudTestSuite_basicInfo.plan_start_timestamp
    optional    integer    body    计划开始时间
  --cloudTestSuite_basicInfo.projectId
    optional    integer    body    项目ID
  --cloudTestSuite_basicInfo.projectUUId
    optional    string    body    项目UUID，与echo的testServiceId字段相同
  --cloudTestSuite_basicInfo.releaseDev
    optional    string    body    版本号
  --cloudTestSuite_basicInfo.result
    optional    integer    body    测试套执行结果
  --cloudTestSuite_basicInfo.status
    optional    integer    body    测试套状态
  --cloudTestSuite_basicInfo.tags.[N]
    optional    array<string>    body    标签
  --cloudTestSuite_basicInfo.testSuiteId
    optional    string    body    测试套id，更新时需要同时传id、testSuiteId，2个字段值相同，与echo的taskId字段相同
  --cloudTestSuite_basicInfo.testSuiteNumber
    optional    string    body    编号
  --cloudTestSuite_basicInfo.type
    optional    integer    body    测试套类型：0为功能测试，1为接口测试，6为Pistar，cloudTest前台传入
  --cloudTestSuite_basicInfo.update_time
    optional    string    body    更新时间
  --cloudTestSuite_basicInfo.update_user
    optional    string    body    更新人
  --cloudTestSuite_basicInfo.update_user_id
    optional    string    body    更新人ID
  --comments
    optional    string    body    -
  --create_time
    optional    string    body    创建时间
  --create_user
    optional    string    body    创建人
  --env_type
    optional    integer    body    环境类型：0表示用例包环境，1表示全局环境
  --environment_group_id
    optional    string    body    environmentId环境信息
  --execute_strategies.advancedConfig.blockEnable
    optional    string    body    分块开关 1:打开 0：关闭，默认：打开
  --execute_strategies.advancedConfig.caseTimeout
    optional    integer    body    用例超时时间
  --execute_strategies.advancedConfig.enableCookie
    optional    string    body    httpClient报存cookie配置：1 保存 0 不保存
  --execute_strategies.advancedConfig.headerDefault
    optional    string    body    关闭默认添加content-type和accept请求头配置：1 打开 0 关闭
  --execute_strategies.advancedConfig.httpTimeout
    optional    integer    body    http请求超时时间
  --execute_strategies.advancedConfig.octopusImage
    optional    string    body    八爪鱼镜像地址
  --execute_strategies.advancedConfig.parallelNumber
    optional    integer    body    并行用例个数
  --execute_strategies.advancedConfig.proxyAuthName
    optional    string    body    代理用户名
  --execute_strategies.advancedConfig.proxyAuthPassword
    optional    string    body    代理密码
  --execute_strategies.advancedConfig.proxyHostName
    optional    string    body    代理服务配置
  --execute_strategies.advancedConfig.proxyPort
    optional    string    body    代理服务配置
  --execute_strategies.advancedConfig.serialRun
    optional    string    body    串行配置
  --execute_strategies.advancedConfig.taskStopTime
    optional    string    body    任务停止时间
  --execute_strategies.advancedConfig.taskTimeout
    optional    integer    body    任务超时时间
  --execute_strategies.dailyReportEnable
    optional    string    body    日报 0 关闭 1开启
  --execute_strategies.executeModel
    optional    string    body    执行顺序 串行 1 并行 2
  --execute_strategies.executePeriodBegin
    optional    string    body    执行区间，开始时间
  --execute_strategies.executePeriodEnd
    optional    string    body    执行区间，开始时间
  --execute_strategies.executeStartTime
    optional    integer    body    执行模式 立即执行 0，延后执行: 延后执行时间
  --execute_strategies.executionTime.[N].beginTime
    optional    string    body    开始时间 00:00
  --execute_strategies.executionTime.[N].endTime
    optional    string    body    结束时间 23:59
  --execute_strategies.executorOption.{*}
    optional    object    body    目前无用字段
  --execute_strategies.executorParameters.{*}
    optional    object    body    deployTest修改properties使用，字段不固定。小网拨测使用该字段修改properties中的ip
  --execute_strategies.failedRetryTimes
    optional    integer    body    失败重试次数
  --execute_strategies.intervalInSeconds
    optional    integer    body    执行间隔
  --execute_strategies.ipKey
    optional    string    body    deployTest使用
  --execute_strategies.location_ids.[N]
    optional    array<string>    body    执行区域
  --execute_strategies.operateNotice.alert_channel
    optional    string    body    发送告警渠道
  --execute_strategies.operateNotice.enable
    optional    string    body    操作通知 0 关闭 1开启
  --execute_strategies.operateNotice.groups.[N].dingTalkHookUrl
    optional    string    body    -
  --execute_strategies.operateNotice.groups.[N].group_name
    optional    string    body    告警组名称
  --execute_strategies.operateNotice.groups.[N].id
    optional    string    body    告警组ID
  --execute_strategies.operateNotice.groups.[N].weChatWorkHookUrl
    optional    string    body    -
  --execute_strategies.operateNotice.groups.[N].weLinkGroupNo
    optional    string    body    -
  --execute_strategies.operateNotice.operateTypes.[N]
    optional    array<string>    body    通知类型列表
  --execute_strategies.pbi
    optional    string    body    deployTest使用
  --execute_strategies.protocol_test.http.request.basic.collect_interval
    optional    integer    body    采集间隔以秒为单位
  --execute_strategies.protocol_test.http.request.basic.sub_task_name
    optional    string    body    子任务名称
  --execute_strategies.protocol_test.http.request.headers.{*}
    optional    string    body    请求头
  --execute_strategies.protocol_test.http.request.method
    optional    string    body    方法
  --execute_strategies.protocol_test.http.request.request_body
    optional    string    body    请求body体
  --execute_strategies.protocol_test.http.request.url
    optional    string    body    url
  --execute_strategies.protocol_test.http.response.response_code.[N]
    optional    array<integer>    body    期望响应的状态码
  --execute_strategies.protocol_test.http.response.response_time
    optional    string    body    期望响应时间
  --execute_strategies.protocol_test.ping.[N].address
    optional    string    body    ping地址
  --execute_strategies.protocol_test.ping.[N].sub_task_name
    optional    string    body    节点名称
  --execute_strategies.protocol_test.point_host.[N]
    optional    array<string>    body    ping/http节点地址
  --execute_strategies.protocol_test.protocol
    optional    string    body    协议
  --execute_strategies.repeatTimes
    optional    integer    body    重试次数，冒烟测试使用
  --execute_strategies.serviceNameCBG
    optional    string    body    deployTest使用
  --execute_strategies.serviceScopeCBG
    optional    string    body    deployTest使用
  --execute_strategies.serviceVersionCBG
    optional    string    body    deployTest使用
  --execute_strategies.testNodeServer
    optional    string    body    不再使用
  --execute_strategies.timeoutMilSec
    optional    integer    body    超时时间
  --execute_strategies.timerExpression
    optional    string    body    执行时间表达式
  --execute_strategies.token
    optional    string    body    deployTest使用
  --executor_type
    optional    string    body    用例类型
  --ext_params.[N].delete
    optional    boolean    body    是否删除
  --ext_params.[N].id
    optional    string    body    参数id
  --ext_params.[N].name
    optional    string    body    参数名称
  --ext_params.[N].sensitiveInfo
    optional    boolean    body    是否敏感信息：true-敏感信息，false-非敏感信息
  --ext_params.[N].value
    optional    string    body    参数值
  --ext_params.[N].variableType
    optional    string    body    参数类型
  --favorite
    optional    string    body    -
  --id
    optional    string    body    唯一ID，主键
  --ipGroup.group_name
    optional    string    body    IP组名称
  --ipGroup.id
    optional    string    body    IP组id
  --ipKey
    optional    string    body    小网拨测替换application的hostIP
  --isDebugTask
    optional    integer    body    任务类型，是否debug任务
  --label
    optional    string    body    执行标签
  --labelName
    optional    string    body    资源池名称
  --labelType
    optional    string    body    资源池类型
  --lastStopTime
    optional    integer    body    最近一次停止时间
  --location_ids.[N]
    optional    array<string>    body    执行区域，冗余处理，修改更新在执行配置字段
  --name
    optional    string    body    任务名
  --planId
    optional    string    body    测试计划Id
  --preTestCaseInfo.alert_template.id
    optional    string    body    告警模板id
  --preTestCaseInfo.alert_template.name
    optional    string    body    告警模板名称
  --preTestCaseInfo.enable
    optional    string    body    0 关闭，1开启
  --preTestCaseInfo.testCases.[N].alert_template.id
    optional    string    body    告警模板id
  --preTestCaseInfo.testCases.[N].alert_template.name
    optional    string    body    告警模板名称
  --preTestCaseInfo.testCases.[N].caseType
    optional    integer    body    tmss用例类型
  --preTestCaseInfo.testCases.[N].executor_type
    optional    string    body    执行机类型
  --preTestCaseInfo.testCases.[N].id
    optional    string    body    用例id
  --preTestCaseInfo.testCases.[N].is_forbidden
    optional    boolean    body    是否收藏
  --preTestCaseInfo.testCases.[N].name
    optional    string    body    用例id
  --preTestCaseInfo.testCases.[N].number
    optional    string    body    用例编号
  --preTestCaseInfo.testCases.[N].project_update_time
    optional    integer    body    用例包更新时间
  --preTestCaseInfo.testCases.[N].scriptProjectName
    optional    string    body    用例包名
  --preTestCaseInfo.testCases.[N].state
    optional    integer    body    用例状态
  --preTestCaseInfo.testCases.[N].svn_script_path
    optional    string    body    svn脚本路径
  --preTestCaseInfo.testCases.[N].tmssVersionUri
    optional    string    body    tmss版本地址
  --resourcePool.id
    optional    string    body    资源池Id，商用版本使用，数据库中对应label字段
  --resourcePool.name
    optional    string    body    资源池类型，商用版本使用，数据库中对应labelName字段
  --resourcePool.type
    optional    string    body    资源池类型，商用版本使用，数据库中对应labelType字段
  --state
    optional    integer    body    任务状态
  --subtaskTotal
    optional    integer    body    子任务总数
  --subtask_id
    optional    string    body    -
  --taskTypeId
    optional    string    body    任务类型
  --testCases.[N].alert_template.id
    optional    string    body    告警模板id
  --testCases.[N].alert_template.name
    optional    string    body    告警模板名称
  --testCases.[N].caseType
    optional    integer    body    tmss用例类型
  --testCases.[N].executor_type
    optional    string    body    执行机类型
  --testCases.[N].id
    optional    string    body    用例id
  --testCases.[N].is_forbidden
    optional    boolean    body    是否收藏
  --testCases.[N].name
    optional    string    body    用例id
  --testCases.[N].number
    optional    string    body    用例编号
  --testCases.[N].project_update_time
    optional    integer    body    用例包更新时间
  --testCases.[N].scriptProjectName
    optional    string    body    用例包名
  --testCases.[N].state
    optional    integer    body    用例状态
  --testCases.[N].svn_script_path
    optional    string    body    svn脚本路径
  --testCases.[N].tmssVersionUri
    optional    string    body    tmss版本地址
  --testSuiteType
    optional    integer    body    测试套类型
  --test_service_id
    optional    string    body    项目id
  --tip
    optional    string    body    提示信息，用于任务操作过程中需要提供给前端的提示信息
  --update_time
    optional    string    body    创建时间
  --update_user
    optional    string    body    更新人
  --version
    optional    string    body    版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTestsuiteInfoUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTestsuiteInfoUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alert_action": "string",
    "alert_config": [
      {
        "alertPeriodBegin": "string",
        "alertPeriodEnd": "string",
        "alert_expression": [
          {
            "expression_operator": "string",
            "metric_name": "string",
            "metric_operator": "string",
            "metric_threshold": 0
          }
        ],
        "blockAlert": {
          "alert_template": {
            "id": "string",
            "name": "string"
          },
          "enable": "string",
          "waitingCount": 0
        },
        "defaultAlertTemplate": {
          "id": "string",
          "name": "string"
        },
        "enable": "string",
        "errorAlert": {
          "alert_template": {
            "id": "string",
            "name": "string"
          },
          "enable": "string",
          "taskErrorPolicy": {
            "sameIpErrorTestCaseCount": 0,
            "sameTestCaseErrorIpCount": "string",
            "testCaseErrorCount": 0,
            "testCaseErrorRatio": 0
          }
        },
        "failedAlert": {
          "cloudAlarm": {
            "cloudServiceName": "string",
            "cloudServiceRegionId": "string",
            "cloudServiceSite": "string",
            "enable": "string",
            "level": "string",
            "microServiceGroupName": "string",
            "microServiceName": "string"
          },
          "taskPolicy": {
            "failed_times": 0,
            "sameIpFailedTestCaseCount": 0,
            "sameTestCaseFailedIpCount": "string",
            "testCaseFailedCount": 0,
            "testCaseFailedRatio": 0
          },
          "testCasePolicy": {
            "failed_times": 0,
            "retryTimes": 0
          },
          "wiseEye": {
            "enable": "string",
            "level": "string",
            "region_key": "string",
            "scope_id": "string",
            "scope_name": "string"
          }
        },
        "recoverNoticeEnable": "string",
        "restrainAlertEnable": "string",
        "resumeAlertTime": "string",
        "resume_alert_num": 0,
        "timeoutAlert": {
          "alert_template": {
            "id": "string",
            "name": "string"
          },
          "enable": "string",
          "task_timeout_policy": {
            "sameIpTimeoutTestCaseCount": 0,
            "sameTestCaseTimeoutIpCount": "string",
            "testCaseTimeoutCount": 0,
            "testCaseTimeoutRatio": 0,
            "timeoutTimes": 0
          },
          "testCaseTimeoutPolicy": {
            "timeoutTimes": 0
          },
          "timeoutRetryTimes": 0
        },
        "timeoutAlertV4": {
          "alert_template": {
            "id": "string",
            "name": "string"
          },
          "enable": "string",
          "task_timeout_policy": {
            "sameIpTimeoutTestCaseCount": 0,
            "sameTestCaseTimeoutIpCount": "string",
            "testCaseTimeoutCount": 0,
            "testCaseTimeoutRatio": 0,
            "timeoutTimes": 0
          },
          "testCaseTimeoutPolicy": {
            "timeoutTimes": 0
          },
          "timeoutRetryTimes": 0
        }
      }
    ],
    "build_products": [
      {
        "name": "string",
        "url": "string"
      }
    ],
    "case_package_env_name": "string",
    "case_package_id": "string",
    "case_package_name": "string",
    "case_total": 0,
    "client_type": "string",
    "cloudTestSuite_basicInfo": {
      "caseOperationInfo": {
        "setUpCasesInfo": [
          {
            "caseType": 0,
            "case_id": "string",
            "is_forbidden": 0,
            "owner": {
              "id": "string",
              "name": "string"
            },
            "result": {
              "id": "string",
              "name": "string"
            },
            "scriptUrl": "string",
            "status": {
              "id": "string",
              "name": "string"
            },
            "testCaseName": "string",
            "testCaseNumber": "string",
            "tmssVersionUri": "string"
          }
        ],
        "tearDownCasesInfo": [
          {
            "caseType": 0,
            "case_id": "string",
            "is_forbidden": 0,
            "owner": {
              "id": "string",
              "name": "string"
            },
            "result": {
              "id": "string",
              "name": "string"
            },
            "scriptUrl": "string",
            "status": {
              "id": "string",
              "name": "string"
            },
            "testCaseName": "string",
            "testCaseNumber": "string",
            "tmssVersionUri": "string"
          }
        ],
        "testCasesInfo": [
          {
            "caseType": 0,
            "case_id": "string",
            "is_forbidden": 0,
            "owner": {
              "id": "string",
              "name": "string"
            },
            "result": {
              "id": "string",
              "name": "string"
            },
            "scriptUrl": "string",
            "status": {
              "id": "string",
              "name": "string"
            },
            "testCaseName": "string",
            "testCaseNumber": "string",
            "tmssVersionUri": "string"
          }
        ]
      },
      "create_time": "string",
      "create_user": "string",
      "create_user_id": "string",
      "description": "string",
      "doc_type": 0,
      "execute_status": 0,
      "execute_times": 0,
      "execute_type": 0,
      "execute_way": "string",
      "expiration_status": 0,
      "extParam": "string",
      "id": "string",
      "iterator_version_uri": "string",
      "moduleId": "string",
      "moduleName": "string",
      "name": "string",
      "nodeId": "string",
      "ownerId": "string",
      "planId": "string",
      "plan_end_timestamp": 0,
      "plan_start_timestamp": 0,
      "projectId": 0,
      "projectUUId": "string",
      "releaseDev": "string",
      "result": 0,
      "status": 0,
      "tags": [
        {}
      ],
      "testSuiteId": "string",
      "testSuiteNumber": "string",
      "type": 0,
      "update_time": "string",
      "update_user": "string",
      "update_user_id": "string"
    },
    "comments": "string",
    "create_time": "string",
    "create_user": "string",
    "env_type": 0,
    "environment_group_id": "string",
    "execute_strategies": {
      "advancedConfig": {
        "blockEnable": "string",
        "caseTimeout": 0,
        "enableCookie": "string",
        "headerDefault": "string",
        "httpTimeout": 0,
        "octopusImage": "string",
        "parallelNumber": 0,
        "proxyAuthName": "string",
        "proxyAuthPassword": "string",
        "proxyHostName": "string",
        "proxyPort": "string",
        "serialRun": "string",
        "taskStopTime": "string",
        "taskTimeout": 0
      },
      "dailyReportEnable": "string",
      "executeModel": "string",
      "executePeriodBegin": "string",
      "executePeriodEnd": "string",
      "executeStartTime": 0,
      "executionTime": [
        {
          "beginTime": "string",
          "endTime": "string"
        }
      ],
      "executorOption": {
        "{*}": "value"
      },
      "executorParameters": {
        "{*}": "value"
      },
      "failedRetryTimes": 0,
      "intervalInSeconds": 0,
      "ipKey": "string",
      "location_ids": [
        {}
      ],
      "operateNotice": {
        "alert_channel": "string",
        "enable": "string",
        "groups": [
          {
            "dingTalkHookUrl": "string",
            "group_name": "string",
            "id": "string",
            "weChatWorkHookUrl": "string",
            "weLinkGroupNo": "string"
          }
        ],
        "operateTypes": [
          {}
        ]
      },
      "pbi": "string",
      "protocol_test": {
        "http": {
          "request": {
            "basic": {
              "collect_interval": 0,
              "sub_task_name": "string"
            },
            "headers": {
              "{*}": "value"
            },
            "method": "string",
            "request_body": "string",
            "url": "string"
          },
          "response": {
            "response_code": [
              {}
            ],
            "response_time": "string"
          }
        },
        "ping": [
          {
            "address": "string",
            "sub_task_name": "string"
          }
        ],
        "point_host": [
          {}
        ],
        "protocol": "string"
      },
      "repeatTimes": 0,
      "serviceNameCBG": "string",
      "serviceScopeCBG": "string",
      "serviceVersionCBG": "string",
      "testNodeServer": "string",
      "timeoutMilSec": 0,
      "timerExpression": "string",
      "token": "string"
    },
    "executor_type": "string",
    "ext_params": [
      {
        "delete": true,
        "id": "string",
        "name": "string",
        "sensitiveInfo": true,
        "value": "string",
        "variableType": "string"
      }
    ],
    "favorite": "string",
    "id": "string",
    "ipGroup": {
      "group_name": "string",
      "id": "string"
    },
    "ipKey": "string",
    "isDebugTask": 0,
    "label": "string",
    "labelName": "string",
    "labelType": "string",
    "lastStopTime": 0,
    "location_ids": [
      {}
    ],
    "name": "string",
    "planId": "string",
    "preTestCaseInfo": {
      "alert_template": {
        "id": "string",
        "name": "string"
      },
      "enable": "string",
      "testCases": [
        {
          "alert_template": {
            "id": "string",
            "name": "string"
          },
          "caseType": 0,
          "executor_type": "string",
          "id": "string",
          "is_forbidden": true,
          "name": "string",
          "number": "string",
          "project_update_time": 0,
          "scriptProjectName": "string",
          "state": 0,
          "svn_script_path": "string",
          "tmssVersionUri": "string"
        }
      ]
    },
    "resourcePool": {
      "id": "string",
      "name": "string",
      "type": "string"
    },
    "state": 0,
    "subtaskTotal": 0,
    "subtask_id": "string",
    "taskTypeId": "string",
    "testCases": [
      {
        "alert_template": {
          "id": "string",
          "name": "string"
        },
        "caseType": 0,
        "executor_type": "string",
        "id": "string",
        "is_forbidden": true,
        "name": "string",
        "number": "string",
        "project_update_time": 0,
        "scriptProjectName": "string",
        "state": 0,
        "svn_script_path": "string",
        "tmssVersionUri": "string"
      }
    ],
    "testSuiteType": 0,
    "test_service_id": "string",
    "tip": "string",
    "update_time": "string",
    "update_user": "string",
    "version": "string"
  },
  "path": {
    "service_id": "value",
    "suite_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTestsuiteInfoUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    -
  error.details.[N]
    array<object>    -
  error.reason
    string    -
  error.url
    string    -
  et_trace_id
    string    对应traceId
  result
    object    响应结果
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"id\": \"v92u00011l81um8t\",\n        \"testServiceId\": \"f8af9c4bf3234d0382846fe2ef21fcb5\",\n        \"updateUser\": \"xxxxxxxxxxxxxxxxxxxxxxxxxxxxx\",\n        \"updateTime\": 1787727417877,\n        \"version\": \"v4\",\n        \"name\": \"78946513213\",\n        \"state\": 0,\n        \"isDebugTask\": 0,\n        \"taskTypeId\": \"2\",\n        \"label\": \"\",\n        \"executorType\": \"10\",\n        \"lastStopTime\": 0,\n        \"ipKey\": \"hostIp\",\n        \"testCases\": [],\n        \"environmentGroupId\": \"c85cafcdf9074bb695602478fd8b72b9\",\n        \"executeStrategies\": {\n            \"locationIds\": [\n                \"cn-north-7\"\n            ],\n            \"intervalInSeconds\": 0,\n            \"timeoutMilSec\": 600000,\n            \"failedRetryTimes\": 0,\n            \"timerExpression\": \"60/86400\",\n            \"dailyReportEnable\": \"0\",\n            \"executeModel\": \"1\",\n            \"executeStartTime\": 0,\n            \"repeatTimes\": 1,\n            \"executePeriodBegin\": \"00:00\",\n            \"executePeriodEnd\": \"23:59\",\n            \"operateNotice\": {},\n            \"executorParameters\": {},\n            \"ipKey\": \"hostIp\",\n            \"advancedConfig\": {\n                \"blockEnable\": \"0\"\n            },\n            \"code_cache_path\": \"\"\n        },\n        \"alertConfig\": {\n            \"enable\": \"0\",\n            \"restrainAlertEnable\": \"1\"\n        },\n        \"caseTotal\": 0,\n        \"testSuiteType\": 1,\n        \"cloudTestSuiteBasicInfo\": {\n            \"id\": \"v92u00011l81um8t\",\n            \"projectId\": 35606742,\n            \"docType\": 0,\n            \"type\": 1,\n            \"executeType\": 0,\n            \"executeWay\": \"1\",\n            \"name\": \"78946513213\",\n            \"tags\": [],\n            \"testSuiteNumber\": \"106\",\n            \"moduleId\": \"\",\n            \"moduleName\": \"未设置\",\n            \"releaseDev\": \"\",\n            \"ownerId\": \"\",\n            \"caseOperationInfo\": {\n                \"setUpCasesInfo\": [],\n                \"tearDownCasesInfo\": [],\n                \"testCasesInfo\": [\n                    {\n                        \"caseId\": \"v92t0001114iv2d7\",\n                        \"isForbidden\": 1\n                    },\n                    {\n                        \"caseId\": \"v92s000110q08sm0\",\n                        \"isForbidden\": 1\n                    }\n                ]\n            },\n            \"testSuiteId\": \"v92u00011l81um8t\",\n            \"executeStatus\": 0,\n            \"description\": \"\",\n            \"projectUUId\": \"f8af9c4bf3234d0382846fe2ef21fcb5\"\n        },\n        \"resourcePool\": {\n            \"id\": \"DEFAULT\",\n            \"type\": \"DEFAULT\",\n            \"name\": \"DEFAULT（默认资源池）\"\n        },\n        \"extParams\": [],\n        \"buildProducts\": [],\n        \"gitInfos\": [],\n        \"comments\": \"v4\",\n        \"testCaseAlertGroups\": [],\n        \"env_type\": 0\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
