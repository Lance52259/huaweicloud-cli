# ListSubTestCaseByConditionsUsing

批量查询子任务用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/testsuite/results/cases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --create_user
    optional    string    body    用例创建者
  --endTime
    optional    integer    body    用例结束时间
  --keyWord
    optional    string    body    -
  --location_id
    optional    string    body    执行机区域ID
  --more
    optional    boolean    body    -
  --page_num
    optional    integer    body    分页时页码
  --page_size
    optional    integer    body    分页时每页大小
  --pid
    optional    string    body    告警策略选择失败后重试时有值
  --results.[N]
    optional    array<integer>    body    cloudTest任务执行结果列表
  --sortBy
    optional    string    body    排序字段
  --stage
    optional    integer    body    用例所处的阶段 0：前置， 1：测试用例 2：后置用例
  --startTime
    optional    integer    body    用例开始时间
  --state
    optional    string    body    状态
  --subtask_id
    optional    string    body    子任务ID
  --subtask_ids.[N]
    optional    array<string>    body    子任务ID列表
  --suiteType
    optional    integer    body    -
  --taskTypeId
    optional    string    body    任务类型
  --task_id
    optional    string    body    任务ID
  --task_ids.[N]
    optional    array<string>    body    任务ID列表
  --test_service_id
    optional    string    body    服务ID
  --testcase_id
    optional    string    body    用例ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListSubTestCaseByConditionsUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListSubTestCaseByConditionsUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_user": "string",
    "endTime": 0,
    "keyWord": "string",
    "location_id": "string",
    "more": true,
    "page_num": 0,
    "page_size": 0,
    "pid": "string",
    "results": [
      {}
    ],
    "sortBy": "string",
    "stage": 0,
    "startTime": 0,
    "state": "string",
    "subtask_id": "string",
    "subtask_ids": [
      {}
    ],
    "suiteType": 0,
    "taskTypeId": "string",
    "task_id": "string",
    "task_ids": [
      {}
    ],
    "test_service_id": "string",
    "testcase_id": "string"
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListSubTestCaseByConditionsUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  end_row
    integer    当前页面最后一个元素在数据库中的行号
  has_next_page
    boolean    是否有下一页
  has_previous_page
    boolean    是否有前一页
  is_first_page
    boolean    是否为第一页
  is_last_page
    boolean    是否为最后一页
  list.[N]
    array<object>    返回结果
  navigateFirstPage
    integer    导航条上的第一页
  navigateLastPage
    integer    导航条上的最后一页
  navigate_pages
    integer    导航页码数
  navigatepageNums.[N]
    array<integer>    所有导航页号
  next_page
    integer    下一页
  page_num
    integer    当前页
  page_size
    integer    每页的数量
  pages
    integer    总页数
  pre_page
    integer    前一页
  size
    integer    当前页的数量
  start_row
    integer    当前页面第一个元素在数据库中的行号
  total
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"status\": \"ok\",\n  \"result\": {\n    \"pageNo\": 1,\n    \"pageSize\": 15,\n    \"totalPage\": 1,\n    \"totalSize\": 1,\n    \"pageList\": [\n      {\n        \"id\": \"f2b06b9f3bc4489b89b0a461b694e86f\",\n        \"createUser\": \"e8d27b5521a64fb28a8fd9c99cd66eyu\",\n        \"createTime\": 1784689052000,\n        \"updateUser\": \"e8d27b5521a64fb28a8fd9c99cd66eyu\",\n        \"updateTime\": 1784689374000,\n        \"testServiceId\": \"85376aff7fa3447e8749bce4c6c7fc76\",\n        \"taskId\": \"v94g00011idgfcf1\",\n        \"subtaskId\": \"e24c624a465149faab801925e8f8fc47\",\n        \"locationId\": \"region_id\",\n        \"testNodeId\": \"101\",\n        \"taskTypeId\": \"2\",\n        \"executorType\": \"10\",\n        \"stage\": 1,\n        \"startTime\": 1784689361639,\n        \"endTime\": 1784689373012,\n        \"state\": 1,\n        \"isDebugTask\": 0,\n        \"testcaseName\": \"test0003\",\n        \"testcaseId\": \"v93b00011h9e5v80\",\n        \"errorReason\": \"FAILURE\",\n        \"executeStrategies\": \"{\\\"locationIds\\\":[\\\"region_id\\\"],\\\"intervalInSeconds\\\":0,\\\"timeoutMilSec\\\":600000,\\\"failedRetryTimes\\\":0,\\\"timerExpression\\\":\\\"60/86400\\\",\\\"dailyReportEnable\\\":\\\"0\\\",\\\"executeModel\\\":\\\"1\\\",\\\"executeStartTime\\\":0,\\\"repeatTimes\\\":1,\\\"executePeriodBegin\\\":\\\"00:00\\\",\\\"executePeriodEnd\\\":\\\"23:59\\\",\\\"operateNotice\\\":{\\\"groups\\\":[]},\\\"executorParameters\\\":{},\\\"ipKey\\\":\\\"hostIp\\\",\\\"advancedConfig\\\":{\\\"blockEnable\\\":\\\"0\\\"},\\\"code_cache_path\\\":\\\"\\\"}\",\n        \"childcaseList\": [ ],\n        \"caseNumber\": \"20362\",\n        \"blockId\": \"ca010c14f7ac4f2fa99c561764691017\",\n        \"jobName\": \"j_8Vv553sL\",\n        \"reasonType\": 0,\n        \"reasonTypeName\": \"\",\n        \"reason\": \"\",\n        \"round\": 1,\n        \"dataSetCount\": 0,\n        \"extraInfo\": {\n          \"id\": \"f2b06b9f3bc4489b89b0a461b694e86f\",\n          \"testServiceId\": \"85376aff7fa3447e8749bce4c6c7fc76\",\n          \"errorReason\": \"FAILURE\"\n        },\n        \"retryCaseParent\": false,\n        \"root\": true,\n        \"shortName\": \"test0003\",\n        \"tmss_case_type\": 0\n      }\n    ]\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
