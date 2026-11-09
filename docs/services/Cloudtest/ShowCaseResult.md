# ShowCaseResult

查询用例结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/versions/{{version_uri}}/testcases/{{case_uri}}/results/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_uri
    required    string    path    用例uri
  --version_uri
    required    string    path    版本ID
  --page_no
    optional    integer    body    当前页数
  --page_size
    optional    integer    body    每页条数
  --release_dev
    optional    string    body    版本号
  --sort_field
    optional    string    body    排序字段
  --sort_type
    optional    string    body    排序类型
  --task_id
    optional    string    body    执行id
  --task_uri
    optional    string    body    测试任务URI
  --uri
    optional    string    body    结果URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowCaseResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowCaseResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "page_no": 1,
    "page_size": 10,
    "release_dev": "1.0.1",
    "sort_field": "name",
    "sort_type": "desc",
    "task_id": "8r89rwq4q",
    "task_uri": "8r89rwq4q",
    "uri": "004t8dtr4e61"
  },
  "path": {
    "case_uri": "value",
    "project_id": "value",
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowCaseResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    结果URI
  result.value.[N].name
    string    用例结果名称
  result.value.[N].author
    string    创建人ID
  result.value.[N].rank
    integer    级别
  result.value.[N].result
    integer    测试结果Code
  result.value.[N].round
    integer    执行批次
  result.value.[N].preparation
    string    前置条件
  result.value.[N].description
    string    描述
  result.value.[N].region
    string    逻辑Region
  result.value.[N].steps.[N].result
    string    结果
  result.value.[N].steps.[N].test_step
    string    测试步骤
  result.value.[N].steps.[N].expect_result
    string    预期结果
  result.value.[N].steps.[N].actual_result
    string    实际结果
  result.value.[N].steps.[N].result_name
    string    测试结果名称
  result.value.[N].number
    string    用例结果编号
  result.value.[N].author_name
    string    创建人名称
  result.value.[N].begin_time
    string    执行开始时间
  result.value.[N].begin_time_timestamp
    integer    执行开始时间时间戳
  result.value.[N].end_time
    string    执行结束时间
  result.value.[N].end_time_timestamp
    integer    执行结束时间时间戳
  result.value.[N].creation_date
    string    创建时间
  result.value.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.[N].last_modified
    string    最后修改时间
  result.value.[N].last_modified_timestamp
    integer    最后修改时间
  result.value.[N].last_change_time
    string    最后变更时间
  result.value.[N].last_change_time_timestamp
    integer    最后变更时间
  result.value.[N].dfx_test_result
    string    DFX测试结果
  result.value.[N].failure_cause
    string    失败原因
  result.value.[N].parent_uri
    string    父节点URI(分支用例URI或迭代用例URI)
  result.value.[N].test_case_uri
    string    分支用例URI
  result.value.[N].test_case_name
    string    用例名称
  result.value.[N].task_uri
    string    测试任务URI
  result.value.[N].result_name
    string    测试结果
  result.value.[N].test_result_ae
    string    是否自动化执行
  result.value.[N].executor_id
    string    执行人ID
  result.value.[N].executor_name
    string    执行人名称
  result.value.[N].task_id
    string    执行机任务ID
  result.value.[N].execute_id
    string    执行ID
  result.value.[N].time_cost
    integer    执行耗时
  result.value.[N].step_txt
    string    测试步骤
  result.value.[N].step_expect
    string    测试步骤期望结果
  result.value.[N].step_actual
    string    测试步骤实际结果
  result.value.[N].step_result
    string    测试步骤结果
  result.value.[N].release_dev
    string    版本号
  result.value.[N].creation_version_uri
    string    创建版本URI
  result.value.[N].version_uri
    string    版本URI
  result.value.[N].project_id
    string    项目ID
  result.value.[N].report_url
    string    第三方过来的执行结果，返回跳转到第三方的url
  result.value.[N].test_case_number
    string    测试用例编号
  result.value.[N].service_type
    string    测试类型
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "page_no": 1,
    "page_size": 15,
    "total": 3,
    "value": [
      {
        "author": "白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花",
        "description": "\u003cp\u003e结果需再次核查\u003c/p\u003e",
        "end_time": "2024-10-16 04:34:48",
        "end_time_timestamp": 1729049688000,
        "last_change_time": "2024-10-16 11:34:26",
        "last_change_time_timestamp": 1729074866000,
        "last_modified": "2024-10-16 11:34:48",
        "last_modified_timestamp": 1729074888000,
        "name": "基线 Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 2,
        "result_name": "待核查",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"2\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "2",
            "result_name": "待核查",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v91o0000vuiikclv",
        "version_uri": "v91k0000vue4uj1s"
      },
      {
        "author": "白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花",
        "end_time": "2024-10-16 04:34:23",
        "end_time_timestamp": 1729049663000,
        "last_change_time": "2024-10-16 11:34:19",
        "last_change_time_timestamp": 1729074859000,
        "last_modified": "2024-10-16 11:34:22",
        "last_modified_timestamp": 1729074862000,
        "name": "基线 Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 1,
        "result_name": "失败",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"1\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "1",
            "result_name": "失败",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v91o0000vuiik5rg",
        "version_uri": "v91k0000vue4uj1s"
      },
      {
        "author": "白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花白莲花",
        "description": "\u003cp\u003e1\u003c/p\u003e",
        "end_time": "2024-10-16 04:34:13",
        "end_time_timestamp": 1729049653000,
        "last_change_time": "2024-10-16 11:34:05",
        "last_change_time_timestamp": 1729074845000,
        "last_modified": "2024-10-16 11:34:13",
        "last_modified_timestamp": 1729074853000,
        "name": "基线 Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 0,
        "result_name": "成功",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"0\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "0",
            "result_name": "成功",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v9220000vuiijnmi",
        "version_uri": "v91k0000vue4uj1s"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
