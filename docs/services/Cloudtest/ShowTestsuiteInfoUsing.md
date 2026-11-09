# ShowTestsuiteInfoUsing

根据任务id查询任务

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/testsuite/{{suite_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --suite_id
    required    string    path    任务id
  --planId
    optional    string    query    测试计划Id
```

## 请求示例

```bash
hcloud Cloudtest ShowTestsuiteInfoUsing --cli-profile=profileName --service_id=value --suite_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alertAction
    string    智能告警开关：0为置灰，1为可用
  alert_config.alert_expression.[N].expression_operator
    string    表达式操作符
  alert_config.alert_expression.[N].metric_name
    string    指标名称
  alert_config.alert_expression.[N].metric_operator
    string    指标操作符
  alert_config.alert_expression.[N].metric_threshold
    integer    指标阈值
  alert_config.alertPeriodBegin
    string    告警区间，开始时间
  alert_config.alertPeriodEnd
    string    告警区间，开始时间
  alert_config.blockAlert.alert_template.id
    string    告警模板id
  alert_config.blockAlert.alert_template.name
    string    告警模板名称
  alert_config.blockAlert.enable
    string    阻塞告警开启 0关闭 1开启
  alert_config.blockAlert.waitingCount
    integer    等待队列大于多少个开始阻塞
  alert_config.defaultAlertTemplate.id
    string    告警模板id
  alert_config.defaultAlertTemplate.name
    string    告警模板名称
  alert_config.enable
    string    告警开启 0关闭 1开启
  alert_config.errorAlert.alert_template.id
    string    告警模板id
  alert_config.errorAlert.alert_template.name
    string    告警模板名称
  alert_config.errorAlert.enable
    string    异常告警是否开启：0关闭，1开启，默认关闭
  alert_config.errorAlert.taskErrorPolicy.sameIpErrorTestCaseCount
    integer    小网拨测：同一个ip异常的用例大于多少个告警
  alert_config.errorAlert.taskErrorPolicy.sameTestCaseErrorIpCount
    string    小网拨测:同一用例在N个IP中异常，并且异常的用例个数达到M个告警
  alert_config.errorAlert.taskErrorPolicy.testCaseErrorCount
    integer    任务中多少个用例异常告警
  alert_config.errorAlert.taskErrorPolicy.testCaseErrorRatio
    integer    任务中多少百分比的用例异常告警
  alert_config.failedAlert.cloudAlarm.cloudServiceName
    string    云服务名称
  alert_config.failedAlert.cloudAlarm.cloudServiceRegionId
    string    云服务区域标识
  alert_config.failedAlert.cloudAlarm.cloudServiceSite
    string    云服务站点：默认中国站
  alert_config.failedAlert.cloudAlarm.enable
    string    是否开启CloudAlarm配置
  alert_config.failedAlert.cloudAlarm.level
    string    告警级别
  alert_config.failedAlert.cloudAlarm.microServiceGroupName
    string    微服务组名称
  alert_config.failedAlert.cloudAlarm.microServiceName
    string    微服务名称
  alert_config.failedAlert.taskPolicy.failed_times
    integer    任务连续失败N次告警
  alert_config.failedAlert.taskPolicy.sameIpFailedTestCaseCount
    integer    小网拨测：同一个ip失败的用例大于多少个告警
  alert_config.failedAlert.taskPolicy.sameTestCaseFailedIpCount
    string    小网拨测:同一用例在N个IP中失败，并且失败的用例个数达到M个
  alert_config.failedAlert.taskPolicy.testCaseFailedCount
    integer    任务中多少个用例失败告警
  alert_config.failedAlert.taskPolicy.testCaseFailedRatio
    integer    任务中多少百分比的用例失败告警
  alert_config.failedAlert.testCasePolicy.failed_times
    integer    单用例失败多少次告警
  alert_config.failedAlert.testCasePolicy.retryTimes
    integer    单用例重试多少次后告警
  alert_config.failedAlert.wiseEye.enable
    string    是否开启云眼告警配置
  alert_config.failedAlert.wiseEye.level
    string    云眼告警级别
  alert_config.failedAlert.wiseEye.region_key
    string    云眼告警区域，目前取值有：china（中国区），asiaAfricaLatin（亚非拉），europe（欧洲）
  alert_config.failedAlert.wiseEye.scope_id
    string    云眼告警id，对应云眼信息中的name
  alert_config.failedAlert.wiseEye.scope_name
    string    云眼告警范围，对应云眼信息中的label
  alert_config.recoverNoticeEnable
    string    告警恢复通知开关 0关闭 1开启
  alert_config.restrainAlertEnable
    string    告警收敛开关 0关闭 1开启
  alert_config.resume_alert_num
    integer    智能告警 成功多少次后发送恢复告警
  alert_config.resumeAlertTime
    string    智能告警 指定时间后发送恢复告警
  alert_config.timeoutAlert.alert_template.id
    string    告警模板id
  alert_config.timeoutAlert.alert_template.name
    string    告警模板名称
  alert_config.timeoutAlert.enable
    string    超时告警开启 0关闭 1开启
  alert_config.timeoutAlert.task_timeout_policy.sameIpTimeoutTestCaseCount
    integer    小网拨测：同一个ip超时的用例大于多少个告警
  alert_config.timeoutAlert.task_timeout_policy.sameTestCaseTimeoutIpCount
    string    小网拨测:同一用例在N个IP中超时，并且超时的用例个数达到M个告警
  alert_config.timeoutAlert.task_timeout_policy.testCaseTimeoutCount
    integer    任务中多少个用例超时告警
  alert_config.timeoutAlert.task_timeout_policy.testCaseTimeoutRatio
    integer    任务中多少百分比的用例超时告警
  alert_config.timeoutAlert.task_timeout_policy.timeoutTimes
    integer    任务连续超时告警
  alert_config.timeoutAlert.testCaseTimeoutPolicy.timeoutTimes
    integer    用例超时多少次告警
  alert_config.timeoutAlert.timeoutRetryTimes
    integer    超时重试次数
  alert_config.timeoutAlertV4.alert_template.id
    string    告警模板id
  alert_config.timeoutAlertV4.alert_template.name
    string    告警模板名称
  alert_config.timeoutAlertV4.enable
    string    超时告警开启 0关闭 1开启
  alert_config.timeoutAlertV4.task_timeout_policy.sameIpTimeoutTestCaseCount
    integer    小网拨测：同一个ip超时的用例大于多少个告警
  alert_config.timeoutAlertV4.task_timeout_policy.sameTestCaseTimeoutIpCount
    string    小网拨测:同一用例在N个IP中超时，并且超时的用例个数达到M个告警
  alert_config.timeoutAlertV4.task_timeout_policy.testCaseTimeoutCount
    integer    任务中多少个用例超时告警
  alert_config.timeoutAlertV4.task_timeout_policy.testCaseTimeoutRatio
    integer    任务中多少百分比的用例超时告警
  alert_config.timeoutAlertV4.task_timeout_policy.timeoutTimes
    integer    任务连续超时告警
  alert_config.timeoutAlertV4.testCaseTimeoutPolicy.timeoutTimes
    integer    用例超时多少次告警
  alert_config.timeoutAlertV4.timeoutRetryTimes
    integer    超时重试次数
  build_products.[N].name
    string    构建产物名称
  build_products.[N].url
    string    构建产物地址
  case_package_env_name
    string    用例环境参数
  case_package_id
    string    用例包ID
  case_package_name
    string    用例包名
  case_total
    integer    用例总数
  client_type
    string    客户端类型，deviceTest使用
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].case_id
    string    用例id
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].caseType
    integer    tmss用例类型
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].is_forbidden
    integer    是否未禁用，1为未禁用，0为已禁用
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].owner.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].owner.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].result.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].result.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].scriptUrl
    string    用例脚本路径
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].status.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].status.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].testCaseName
    string    用例名称
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].testCaseNumber
    string    用例编号
  cloudTestSuite_basicInfo.caseOperationInfo.setUpCasesInfo.[N].tmssVersionUri
    string    tmss版本地址
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].case_id
    string    用例id
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].caseType
    integer    tmss用例类型
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].is_forbidden
    integer    是否未禁用，1为未禁用，0为已禁用
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].owner.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].owner.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].result.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].result.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].scriptUrl
    string    用例脚本路径
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].status.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].status.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].testCaseName
    string    用例名称
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].testCaseNumber
    string    用例编号
  cloudTestSuite_basicInfo.caseOperationInfo.tearDownCasesInfo.[N].tmssVersionUri
    string    tmss版本地址
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].case_id
    string    用例id
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].caseType
    integer    tmss用例类型
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].is_forbidden
    integer    是否未禁用，1为未禁用，0为已禁用
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].owner.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].owner.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].result.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].result.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].scriptUrl
    string    用例脚本路径
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].status.id
    string    id
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].status.name
    string    id对应的名称
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].testCaseName
    string    用例名称
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].testCaseNumber
    string    用例编号
  cloudTestSuite_basicInfo.caseOperationInfo.testCasesInfo.[N].tmssVersionUri
    string    tmss版本地址
  cloudTestSuite_basicInfo.create_time
    string    创建时间
  cloudTestSuite_basicInfo.create_user
    string    创建人
  cloudTestSuite_basicInfo.create_user_id
    string    创建人ID
  cloudTestSuite_basicInfo.description
    string    描述信息
  cloudTestSuite_basicInfo.doc_type
    integer    数据类型：0为测试套，1为文件夹，cloudTest前台传入
  cloudTestSuite_basicInfo.execute_status
    integer    测试套状态
  cloudTestSuite_basicInfo.execute_times
    integer    执行总次数
  cloudTestSuite_basicInfo.execute_type
    integer    执行类型：0为冒烟测试，1为定时执行
  cloudTestSuite_basicInfo.execute_way
    string    执行方式：1为串行，2为并行，与echo的executeModel字段相同
  cloudTestSuite_basicInfo.expiration_status
    integer    测试套超期状态
  cloudTestSuite_basicInfo.extParam
    string    参数配置
  cloudTestSuite_basicInfo.id
    string    唯一ID，主键
  cloudTestSuite_basicInfo.iterator_version_uri
    string    测试计划Uri，TMSS需要此值
  cloudTestSuite_basicInfo.moduleId
    string    模块Id
  cloudTestSuite_basicInfo.moduleName
    string    模块名称
  cloudTestSuite_basicInfo.name
    string    测试套名称，与echo的name字段相同
  cloudTestSuite_basicInfo.nodeId
    string    目录Id
  cloudTestSuite_basicInfo.ownerId
    string    处理者ID
  cloudTestSuite_basicInfo.planId
    string    测试计划id，可为空
  cloudTestSuite_basicInfo.plan_end_timestamp
    integer    计划结束时间
  cloudTestSuite_basicInfo.plan_start_timestamp
    integer    计划开始时间
  cloudTestSuite_basicInfo.projectId
    integer    项目ID
  cloudTestSuite_basicInfo.projectUUId
    string    项目UUID，与echo的testServiceId字段相同
  cloudTestSuite_basicInfo.releaseDev
    string    版本号
  cloudTestSuite_basicInfo.result
    integer    测试套执行结果
  cloudTestSuite_basicInfo.status
    integer    测试套状态
  cloudTestSuite_basicInfo.tags.[N]
    array<string>    标签
  cloudTestSuite_basicInfo.testSuiteId
    string    测试套id，更新时需要同时传id、testSuiteId，2个字段值相同，与echo的taskId字段相同
  cloudTestSuite_basicInfo.testSuiteNumber
    string    编号
  cloudTestSuite_basicInfo.type
    integer    测试套类型：0为功能测试，1为接口测试，6为Pistar，cloudTest前台传入
  cloudTestSuite_basicInfo.update_time
    string    更新时间
  cloudTestSuite_basicInfo.update_user
    string    更新人
  cloudTestSuite_basicInfo.update_user_id
    string    更新人ID
  comments
    string    版本
  create_time
    string    创建时间
  create_user
    string    创建人
  env_type
    integer    环境类型（内部工具使用）：0表示用例包环境，1表示全局环境
  environment_group_id
    string    environmentId环境信息
  executeStrategies.advancedConfig.blockEnable
    string    分块开关 1:打开 0：关闭，默认：打开
  executeStrategies.advancedConfig.caseTimeout
    integer    用例超时时间
  executeStrategies.advancedConfig.enableCookie
    string    httpClient报存cookie配置：1 保存 0 不保存
  executeStrategies.advancedConfig.headerDefault
    string    关闭默认添加content-type和accept请求头配置：1 打开 0 关闭
  executeStrategies.advancedConfig.httpTimeout
    integer    http请求超时时间
  executeStrategies.advancedConfig.octopusImage
    string    八爪鱼镜像地址
  executeStrategies.advancedConfig.parallelNumber
    integer    并行用例个数
  executeStrategies.advancedConfig.proxyAuthName
    string    代理用户名
  executeStrategies.advancedConfig.proxyAuthPassword
    string    代理密码
  executeStrategies.advancedConfig.proxyHostName
    string    代理服务配置
  executeStrategies.advancedConfig.proxyPort
    string    代理服务配置
  executeStrategies.advancedConfig.serialRun
    string    串行配置
  executeStrategies.advancedConfig.taskStopTime
    string    任务停止时间
  executeStrategies.advancedConfig.taskTimeout
    integer    任务超时时间
  executeStrategies.dailyReportEnable
    string    日报 0 关闭 1开启
  executeStrategies.executeModel
    string    执行顺序 串行 1 并行 2
  executeStrategies.executePeriodBegin
    string    执行区间，开始时间
  executeStrategies.executePeriodEnd
    string    执行区间，开始时间
  executeStrategies.executeStartTime
    integer    执行模式 立即执行 0，延后执行: 延后执行时间
  executeStrategies.executionTime.[N].beginTime
    string    开始时间 00:00
  executeStrategies.executionTime.[N].endTime
    string    结束时间 23:59
  executeStrategies.executorOption.{*}
    object    目前无用字段
  executeStrategies.executorParameters.{*}
    object    deployTest修改properties使用，字段不固定。小网拨测使用该字段修改properties中的ip
  executeStrategies.failedRetryTimes
    integer    失败重试次数
  executeStrategies.intervalInSeconds
    integer    执行间隔
  executeStrategies.ipKey
    string    deployTest使用
  executeStrategies.location_ids.[N]
    array<string>    执行区域
  executeStrategies.operateNotice.alert_channel
    string    发送告警渠道
  executeStrategies.operateNotice.enable
    string    操作通知 0 关闭 1开启
  executeStrategies.operateNotice.groups.[N].dingTalkHookUrl
    string    -
  executeStrategies.operateNotice.groups.[N].group_name
    string    告警组名称
  executeStrategies.operateNotice.groups.[N].id
    string    告警组ID
  executeStrategies.operateNotice.groups.[N].weChatWorkHookUrl
    string    -
  executeStrategies.operateNotice.groups.[N].weLinkGroupNo
    string    -
  executeStrategies.operateNotice.operateTypes.[N]
    array<string>    通知类型列表
  executeStrategies.pbi
    string    deployTest使用
  executeStrategies.protocol_test.http.request.basic.collect_interval
    integer    采集间隔以秒为单位
  executeStrategies.protocol_test.http.request.basic.sub_task_name
    string    子任务名称
  executeStrategies.protocol_test.http.request.headers.{*}
    string    请求头
  executeStrategies.protocol_test.http.request.method
    string    方法
  executeStrategies.protocol_test.http.request.request_body
    string    请求body体
  executeStrategies.protocol_test.http.request.url
    string    url
  executeStrategies.protocol_test.http.response.response_code.[N]
    array<integer>    期望响应的状态码
  executeStrategies.protocol_test.http.response.response_time
    string    期望响应时间
  executeStrategies.protocol_test.ping.[N].address
    string    ping地址
  executeStrategies.protocol_test.ping.[N].sub_task_name
    string    节点名称
  executeStrategies.protocol_test.point_host.[N]
    array<string>    ping/http节点地址
  executeStrategies.protocol_test.protocol
    string    协议
  executeStrategies.repeatTimes
    integer    重试次数，冒烟测试使用
  executeStrategies.serviceNameCBG
    string    deployTest使用
  executeStrategies.serviceScopeCBG
    string    deployTest使用
  executeStrategies.serviceVersionCBG
    string    deployTest使用
  executeStrategies.testNodeServer
    string    不再使用
  executeStrategies.timeoutMilSec
    integer    超时时间
  executeStrategies.timerExpression
    string    执行时间表达式
  executeStrategies.token
    string    deployTest使用
  executor_type
    string    用例类型
  extParams.[N].delete
    boolean    是否删除
  extParams.[N].id
    string    参数id
  extParams.[N].name
    string    参数名称
  extParams.[N].sensitiveInfo
    boolean    是否敏感信息：true-敏感信息，false-非敏感信息
  extParams.[N].value
    string    参数值
  extParams.[N].variableType
    string    参数类型
  favorite
    string    收藏
  id
    string    唯一ID，主键
  ipGroup.group_name
    string    IP组名称
  ipGroup.id
    string    IP组id
  ipKey
    string    小网拨测替换application的hostIP
  isDebugTask
    integer    任务类型，是否debug任务
  label
    string    执行标签
  labelName
    string    商用资源池名称
  labelType
    string    商用资源池类型
  lastStopTime
    integer    最近一次停止时间
  location_ids.[N]
    array<string>    执行区域，冗余处理，修改更新在执行配置字段
  name
    string    任务名
  planId
    string    测试计划Id
  preTestCaseInfo.alert_template.id
    string    告警模板id
  preTestCaseInfo.alert_template.name
    string    告警模板名称
  preTestCaseInfo.enable
    string    0 关闭，1开启
  preTestCaseInfo.testCases.[N].alert_template.id
    string    告警模板id
  preTestCaseInfo.testCases.[N].alert_template.name
    string    告警模板名称
  preTestCaseInfo.testCases.[N].caseType
    integer    tmss用例类型
  preTestCaseInfo.testCases.[N].executor_type
    string    执行机类型
  preTestCaseInfo.testCases.[N].id
    string    用例id
  preTestCaseInfo.testCases.[N].is_forbidden
    boolean    是否收藏
  preTestCaseInfo.testCases.[N].name
    string    用例id
  preTestCaseInfo.testCases.[N].number
    string    用例编号
  preTestCaseInfo.testCases.[N].project_update_time
    integer    用例包更新时间
  preTestCaseInfo.testCases.[N].scriptProjectName
    string    用例包名
  preTestCaseInfo.testCases.[N].state
    integer    用例状态
  preTestCaseInfo.testCases.[N].svn_script_path
    string    svn脚本路径
  preTestCaseInfo.testCases.[N].tmssVersionUri
    string    tmss版本地址
  resourcePool.id
    string    资源池Id，商用版本使用，数据库中对应label字段
  resourcePool.name
    string    资源池类型，商用版本使用，数据库中对应labelName字段
  resourcePool.type
    string    资源池类型，商用版本使用，数据库中对应labelType字段
  state
    integer    任务状态
  subtask_id
    string    商用apitest冒烟测试使用
  subtaskTotal
    integer    子任务总数
  taskTypeId
    string    任务类型：{@link TaskType}
  testCaseAlertGroups.[N].alertTemplateId
    string    用例对应的告警模板id
  testCaseAlertGroups.[N].testcase_id
    string    测试用例id
  testCases.[N].alert_template.id
    string    告警模板id
  testCases.[N].alert_template.name
    string    告警模板名称
  testCases.[N].caseType
    integer    tmss用例类型
  testCases.[N].executor_type
    string    执行机类型
  testCases.[N].id
    string    用例id
  testCases.[N].is_forbidden
    boolean    是否收藏
  testCases.[N].name
    string    用例id
  testCases.[N].number
    string    用例编号
  testCases.[N].project_update_time
    integer    用例包更新时间
  testCases.[N].scriptProjectName
    string    用例包名
  testCases.[N].state
    integer    用例状态
  testCases.[N].svn_script_path
    string    svn脚本路径
  testCases.[N].tmssVersionUri
    string    tmss版本地址
  test_service_id
    string    项目id
  testSuiteType
    integer    测试套类型，商用版本使用
  tip
    string    提示信息，用于任务操作过程中需要提供给前端的提示信息
  update_time
    string    创建时间
  update_user
    string    更新人
  version
    string    版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"id\": \"v92u00011l81um8t\",\n        \"testServiceId\": \"f8af9c4bf3234d0382846fe2ef21fcb5\",\n        \"createUser\": \"AA\",\n        \"createTime\": 1787727249000,\n        \"updateUser\": \"AA\",\n        \"updateTime\": 1787727249000,\n        \"version\": \"v4\",\n        \"name\": \"78946513213\",\n        \"state\": 0,\n        \"isDebugTask\": 0,\n        \"taskTypeId\": \"2\",\n        \"label\": \"DEFAULT\",\n        \"labelType\": \"DEFAULT\",\n        \"labelName\": \"DEFAULT\",\n        \"executorType\": \"10\",\n        \"lastStopTime\": 0,\n        \"ipKey\": \"hostIp\",\n        \"preTestCaseInfo\": {\n            \"enable\": \"0\",\n            \"testCases\": []\n        },\n        \"testCases\": [\n            {\n                \"id\": \"v92t0001114iv2d7\",\n                \"name\": \"test勿删1\",\n                \"number\": \"109\",\n                \"svnScriptPath\": \"ApiTest/ApiTest_alpha/src/scripts/user/Case_66896032ace444968fd65691aa4c26e0_4.java\",\n                \"isForbidden\": false,\n                \"caseType\": 0,\n                \"tmssVersionUri\": \"v92u000110pii5k4\"\n            }\n        ],\n        \"environmentGroupId\": \"c85cafcdf9074bb695602478fd8b72b9\",\n        \"executeStrategies\": {\n            \"locationIds\": [\n                \"cn-north-7\"\n            ],\n            \"intervalInSeconds\": 0,\n            \"timeoutMilSec\": 600000,\n            \"failedRetryTimes\": 0,\n            \"timerExpression\": \"60/86400\",\n            \"dailyReportEnable\": \"0\",\n            \"executeModel\": \"1\",\n            \"executeStartTime\": 0,\n            \"repeatTimes\": 1,\n            \"executePeriodBegin\": \"00:00\",\n            \"executePeriodEnd\": \"23:59\",\n            \"operateNotice\": {\n                \"groups\": []\n            },\n            \"executorParameters\": {},\n            \"ipKey\": \"hostIp\",\n            \"advancedConfig\": {\n                \"blockEnable\": \"0\"\n            },\n            \"code_cache_path\": \"\"\n        },\n        \"alertConfig\": {\n            \"enable\": \"0\",\n            \"restrainAlertEnable\": \"1\",\n            \"recoverNoticeEnable\": \"1\",\n            \"errorAlert\": {\n                \"enable\": \"0\"\n            }\n        },\n        \"locationIds\": [\n            \"cn-north-7\"\n        ],\n        \"caseTotal\": 0,\n        \"testSuiteType\": 1,\n        \"cloudTestSuiteBasicInfo\": {\n            \"id\": \"v92u00011l81um8t\",\n            \"createUser\": \"AA\",\n            \"createTime\": \"2026-08-26 14:54:08\",\n            \"docType\": 0,\n            \"type\": 1,\n            \"executeType\": 0,\n            \"executeWay\": \"1\",\n            \"name\": \"78946513213\",\n            \"tags\": [],\n            \"testSuiteNumber\": \"106\",\n            \"releaseDev\": \"\",\n            \"ownerId\": \"\",\n            \"caseOperationInfo\": {\n                \"setUpCasesInfo\": [],\n                \"tearDownCasesInfo\": [],\n                \"testCasesInfo\": [\n                    {\n                        \"caseId\": \"v92t0001114iv2d7\",\n                        \"isForbidden\": 1,\n                        \"testCaseName\": \"test勿删1\",\n                        \"testCaseNumber\": \"109\",\n                        \"scriptUrl\": \"ApiTest/ApiTest_alpha/src/scripts/user/Case_66896032ace444968fd65691aa4c26e0_4.java\",\n                        \"status\": {\n                            \"id\": \"0\",\n                            \"name\": \"新建\"\n                        },\n                        \"result\": {\n                            \"id\": \"-1\"\n                        },\n                        \"owner\": {\n                            \"id\": \"\"\n                        },\n                        \"caseType\": 0,\n                        \"tmssVersionUri\": \"v92u000110pii5k4\",\n                        \"rank\": 2,\n                        \"creationDate\": \"2025-12-19 17:20:18\",\n                        \"serviceType\": \"1\"\n                    }\n                ]\n            },\n            \"testSuiteId\": \"v92u00011l81um8t\",\n            \"status\": 0,\n            \"executeStatus\": 0,\n            \"description\": \"\",\n            \"projectUUId\": \"f8af9c4bf3234d0382846fe2ef21fcb5\",\n            \"branch_uri\": \"v92u000110pii5k4\"\n        },\n        \"resourcePool\": {\n            \"id\": \"DEFAULT\",\n            \"type\": \"DEFAULT\"\n        },\n        \"planId\": \"v92u000110pii5k4\",\n        \"extParams\": [],\n        \"buildProducts\": [],\n        \"gitInfos\": [],\n        \"comments\": \"v4\",\n        \"favorite\": \"0\",\n        \"testCaseAlertGroups\": [],\n        \"env_type\": 0\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
