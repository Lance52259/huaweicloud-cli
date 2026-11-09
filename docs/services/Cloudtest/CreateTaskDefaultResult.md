# CreateTaskDefaultResult

初始化测试任务执行记录

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/tasks/{{task_uri}}/results/init`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_uri
    required    string    path    任务uri
  --is_query
    optional    boolean    body    是否只查询，不初始化（如果不存在）
  --release_dev
    optional    string    body    版本信息
  --version_uri
    optional    string    body    分支/迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateTaskDefaultResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateTaskDefaultResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_query": false,
    "release_dev": "1.0.1",
    "version_uri": "001talvnd09"
  },
  "path": {
    "project_id": "value",
    "task_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateTaskDefaultResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.flag
    boolean    标志
  result.value.uri
    string    URI
  result.value.task_result_vo.uri
    string    结果URI
  result.value.task_result_vo.name
    string    测试套名称
  result.value.task_result_vo.task_uri
    string    任务uri
  result.value.task_result_vo.description
    string    描述
  result.value.task_result_vo.owner
    string    责任人
  result.value.task_result_vo.owner_name
    string    责任人名称
  result.value.task_result_vo.release_dev
    string    发布版本号
  result.value.task_result_vo.version_uri
    string    分支/迭代uri
  result.value.task_result_vo.creator
    string    创建人id
  result.value.task_result_vo.creator_name
    string    创建人名称
  result.value.task_result_vo.create_time
    string    创建时间
  result.value.task_result_vo.create_time_timestamp
        创建时间时间戳
  result.value.task_result_vo.updator
    string    更新人
  result.value.task_result_vo.updator_name
    string    更新人名称
  result.value.task_result_vo.update_time
    string    更新人名称
  result.value.task_result_vo.update_time_timestamp
        更新时间时间戳
  result.value.task_result_vo.start_time
    string    开始时间
  result.value.task_result_vo.start_time_timestamp
        开始时间时间戳
  result.value.task_result_vo.end_time
    string    结束时间
  result.value.task_result_vo.end_time_timestamp
        开始时间时间戳
  result.value.task_result_vo.result_code
        执行结果Code
  result.value.task_result_vo.result_name
    string    测试结果名称
  result.value.task_result_vo.finish_flg
        测试任务是否执行完成（0：未完成，1：已完成）
  result.value.task_result_vo.project_uuid
    string    项目id
  result.value.update_case_uri_list.[N]
    array<string>    更新用例
  result.value.test_case_result_list.[N].uri
    string    结果URI
  result.value.test_case_result_list.[N].name
    string    用例结果名称
  result.value.test_case_result_list.[N].author
    string    创建人ID
  result.value.test_case_result_list.[N].rank
    integer    级别
  result.value.test_case_result_list.[N].result
    integer    测试结果Code
  result.value.test_case_result_list.[N].round
    integer    执行批次
  result.value.test_case_result_list.[N].preparation
    string    前置条件
  result.value.test_case_result_list.[N].description
    string    描述
  result.value.test_case_result_list.[N].region
    string    逻辑Region
  result.value.test_case_result_list.[N].steps.[N].result
    string    结果
  result.value.test_case_result_list.[N].steps.[N].test_step
    string    测试步骤
  result.value.test_case_result_list.[N].steps.[N].expect_result
    string    预期结果
  result.value.test_case_result_list.[N].steps.[N].actual_result
    string    实际结果
  result.value.test_case_result_list.[N].steps.[N].result_name
    string    测试结果名称
  result.value.test_case_result_list.[N].number
    string    用例结果编号
  result.value.test_case_result_list.[N].author_name
    string    创建人名称
  result.value.test_case_result_list.[N].begin_time
    string    执行开始时间
  result.value.test_case_result_list.[N].begin_time_timestamp
    integer    执行开始时间时间戳
  result.value.test_case_result_list.[N].end_time
    string    执行结束时间
  result.value.test_case_result_list.[N].end_time_timestamp
    integer    执行结束时间时间戳
  result.value.test_case_result_list.[N].creation_date
    string    创建时间
  result.value.test_case_result_list.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.test_case_result_list.[N].last_modified
    string    最后修改时间
  result.value.test_case_result_list.[N].last_modified_timestamp
    integer    最后修改时间
  result.value.test_case_result_list.[N].last_change_time
    string    最后变更时间
  result.value.test_case_result_list.[N].last_change_time_timestamp
    integer    最后变更时间
  result.value.test_case_result_list.[N].dfx_test_result
    string    DFX测试结果
  result.value.test_case_result_list.[N].failure_cause
    string    失败原因
  result.value.test_case_result_list.[N].parent_uri
    string    父节点URI(分支用例URI或迭代用例URI)
  result.value.test_case_result_list.[N].test_case_uri
    string    分支用例URI
  result.value.test_case_result_list.[N].test_case_name
    string    用例名称
  result.value.test_case_result_list.[N].task_uri
    string    测试任务URI
  result.value.test_case_result_list.[N].result_name
    string    测试结果
  result.value.test_case_result_list.[N].test_result_ae
    string    是否自动化执行
  result.value.test_case_result_list.[N].executor_id
    string    执行人ID
  result.value.test_case_result_list.[N].executor_name
    string    执行人名称
  result.value.test_case_result_list.[N].task_id
    string    执行机任务ID
  result.value.test_case_result_list.[N].execute_id
    string    执行ID
  result.value.test_case_result_list.[N].time_cost
    integer    执行耗时
  result.value.test_case_result_list.[N].step_txt
    string    测试步骤
  result.value.test_case_result_list.[N].step_expect
    string    测试步骤期望结果
  result.value.test_case_result_list.[N].step_actual
    string    测试步骤实际结果
  result.value.test_case_result_list.[N].step_result
    string    测试步骤结果
  result.value.test_case_result_list.[N].release_dev
    string    版本号
  result.value.test_case_result_list.[N].creation_version_uri
    string    创建版本URI
  result.value.test_case_result_list.[N].version_uri
    string    版本URI
  result.value.test_case_result_list.[N].project_id
    string    项目ID
  result.value.test_case_result_list.[N].report_url
    string    第三方过来的执行结果，返回跳转到第三方的url
  result.value.test_case_result_list.[N].test_case_number
    string    测试用例编号
  result.value.test_case_result_list.[N].service_type
    string    测试类型
  result.reason
    string    业务失败的提示内容
  result.page_size
    integer    每页展示条数
  result.page_no
    integer    页码
  result.has_more
    boolean    是否有更多
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    本次请求的受理的服务地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "flag": false,
      "task_result_vo": {
        "create_time": "2021-01-01T00:00:00Z",
        "create_time_timestamp": 1660617231016,
        "creator": "b088303066476b9eaefdb44aa23bca",
        "creator_name": "b088303066476b9eaefdb44aa23bca",
        "description": "描述",
        "end_time": "2021-01-01T00:00:00Z",
        "end_time_timestamp": 1660617231016,
        "finish_flg": 1,
        "name": "测试套名称",
        "owner": "责任人id",
        "owner_name": "责任人名称",
        "project_uuid": "klasier2dfj3qaw4jedfts",
        "release_dev": "版本号",
        "result_code": 1,
        "result_name": "成功",
        "start_time": "2021-01-01T00:00:00Z",
        "start_time_timestamp": 1660617231016,
        "task_uri": "001s16gt6q5",
        "update_time": "b088303066476b9eaefdb44aa23bca",
        "update_time_timestamp": 1660617231016,
        "updator": "更新人id",
        "updator_name": "b088303066476b9eaefdb44aa23bca",
        "uri": "001s91rs7kr",
        "version_uri": "b9eaw1es2fdb12"
      },
      "test_case_result_list": [
        {
          "author": "b088303066476b9eaefdb44aa23bca",
          "author_name": "名称",
          "begin_time": "string",
          "begin_time_timestamp": 1660617231016,
          "creation_date": "2021-01-01 00:00:00",
          "creation_date_timestamp": 1660617231016,
          "creation_version_uri": "8r89rwq4q",
          "description": "描述",
          "dfx_test_result": "DFX测试结果",
          "end_time": "string",
          "end_time_timestamp": 1660617231016,
          "execute_id": "名称",
          "executor_id": "b088303066476b9eaefdb44aa23bca",
          "executor_name": "名称",
          "failure_cause": "失败原因",
          "last_change_time": "string",
          "last_change_time_timestamp": 1660617231016,
          "last_modified": "string",
          "last_modified_timestamp": 1660617231016,
          "name": "master Result2020-10-09",
          "number": "NumberTestCase001",
          "parent_uri": "002s8g637u51",
          "preparation": "前置条件",
          "project_id": "f548dd75dcd54c2ea91baaea9d37e6a0",
          "rank": 1,
          "region": "cn-north-7",
          "release_dev": "1.0.1",
          "report_url": "第三方url地址",
          "result": 3,
          "result_name": "成功",
          "round": 3,
          "service_type": "0",
          "step_actual": "测试步骤实际结果",
          "step_expect": "测试步骤期望结果",
          "step_result": "测试步骤结果",
          "step_txt": "测试步骤",
          "steps": [
            {
              "actual_result": "\u003cp\u003e实际结果：\u003c/p\u003e",
              "expect_result": "\u003cp\u003e预期结果：\u003c/p\u003e",
              "result": "1",
              "result_name": "成功",
              "test_step": "\u003cp\u003e步骤描述：\u003c/p\u003e"
            }
          ],
          "task_id": "名称",
          "task_uri": "002s8g637u51",
          "test_case_name": "002s8g637u51",
          "test_case_number": "测试用例编号",
          "test_case_uri": "002s8g637u51",
          "test_result_ae": "1",
          "time_cost": 100,
          "uri": "001s91rs7kr",
          "version_uri": "8r89rwq4q"
        }
      ],
      "update_case_uri_list": [
        "string"
      ],
      "uri": "001s16gt6q5"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
