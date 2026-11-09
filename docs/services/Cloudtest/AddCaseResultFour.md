# AddCaseResultFour

设置用例结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/versions/{{version_uri}}/testcases/{{case_uri}}/results`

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
  --description
    optional    string    body    描述
  --name
    optional    string    body    结果名字
  --preparation
    optional    string    body    前置条件
  --release_dev
    optional    string    body    版本号
  --result
    optional    string    body    用例结果
  --status
    optional    string    body    任务状态
  --steps.[N].actual_result
    optional    string    body    步骤实际结果
  --steps.[N].expect_result
    optional    string    body    步骤期望结果
  --steps.[N].result
    optional    string    body    步骤结果值
  --steps.[N].test_step
    optional    string    body    用例操作步骤
  --task_result_uri
    optional    string    body    测试套结果URI
  --task_uri
    optional    string    body    任务URI
  --uri
    optional    string    body    主键
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest AddCaseResultFour --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest AddCaseResultFour --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "描述",
    "name": "样例测试用例 Result2022-04-15",
    "preparation": "前置条件",
    "release_dev": "1.0.1",
    "result": "0",
    "status": "1",
    "steps": [
      {
        "actual_result": "0",
        "expect_result": "2",
        "result": "1",
        "test_step": "用例操作步骤"
      }
    ],
    "task_result_uri": "v9040000tng5selo",
    "task_uri": "v9040000tnlrtsli",
    "uri": "v9040000tl04ks4b"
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
hcloud Cloudtest AddCaseResultFour --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    结果URI
  result.value.name
    string    用例结果名称
  result.value.author
    string    创建人ID
  result.value.rank
    integer    级别
  result.value.result
    integer    测试结果Code
  result.value.round
    integer    执行批次
  result.value.preparation
    string    前置条件
  result.value.description
    string    描述
  result.value.region
    string    逻辑Region
  result.value.steps.[N].result
    string    结果
  result.value.steps.[N].test_step
    string    测试步骤
  result.value.steps.[N].expect_result
    string    预期结果
  result.value.steps.[N].actual_result
    string    实际结果
  result.value.steps.[N].result_name
    string    测试结果名称
  result.value.number
    string    用例结果编号
  result.value.author_name
    string    创建人名称
  result.value.begin_time
    string    执行开始时间
  result.value.begin_time_timestamp
    integer    执行开始时间时间戳
  result.value.end_time
    string    执行结束时间
  result.value.end_time_timestamp
    integer    执行结束时间时间戳
  result.value.creation_date
    string    创建时间
  result.value.creation_date_timestamp
    integer    创建时间时间戳
  result.value.last_modified
    string    最后修改时间
  result.value.last_modified_timestamp
    integer    最后修改时间
  result.value.last_change_time
    string    最后变更时间
  result.value.last_change_time_timestamp
    integer    最后变更时间
  result.value.dfx_test_result
    string    DFX测试结果
  result.value.failure_cause
    string    失败原因
  result.value.parent_uri
    string    父节点URI(分支用例URI或迭代用例URI)
  result.value.test_case_uri
    string    分支用例URI
  result.value.test_case_name
    string    用例名称
  result.value.task_uri
    string    测试任务URI
  result.value.result_name
    string    测试结果
  result.value.test_result_ae
    string    是否自动化执行
  result.value.executor_id
    string    执行人ID
  result.value.executor_name
    string    执行人名称
  result.value.task_id
    string    执行机任务ID
  result.value.execute_id
    string    执行ID
  result.value.time_cost
    integer    执行耗时
  result.value.step_txt
    string    测试步骤
  result.value.step_expect
    string    测试步骤期望结果
  result.value.step_actual
    string    测试步骤实际结果
  result.value.step_result
    string    测试步骤结果
  result.value.release_dev
    string    版本号
  result.value.creation_version_uri
    string    创建版本URI
  result.value.version_uri
    string    版本URI
  result.value.project_id
    string    项目ID
  result.value.report_url
    string    第三方过来的执行结果，返回跳转到第三方的url
  result.value.test_case_number
    string    测试用例编号
  result.value.service_type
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
    "value": {
      "creation_date": "2025-04-22 11:10:43",
      "creation_date_timestamp": 1745291443337,
      "project_uuid": "921f36d2f72245529d33876525abcbeb",
      "time_cost": 0,
      "uri": "vd1m00010dnahh2b"
    }
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
