# ShowTestCaseReviews

根据用例查询评审记录

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/testcases/{{testcase_uri}}/review`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --testcase_uri
    required    string    path    分支用例URI
  --page_no
    required    integer    query    当前页数
  --page_size
    required    integer    query    每页条数
  --project_uuid
    required    string    query    项目id
  --version_uri
    required    string    query    版本URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowTestCaseReviews --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowTestCaseReviews --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "testcase_uri": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "project_uuid": "value",
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowTestCaseReviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    评审URI
  result.value.[N].testcase_name
    string    用例名称
  result.value.[N].testcase_number
    string    用例编号
  result.value.[N].testcase_stage
    string    用例阶段
  result.value.[N].testcase_last_modified
    string    用例修改时间
  result.value.[N].testcase_last_modified_timestamp
    integer    用例修改时间时间戳
  result.value.[N].testcase_uri
    string    分支用例URI
  result.value.[N].version_uri
    string    版本URI
  result.value.[N].version_name
    string    版本名称
  result.value.[N].comment
    string    评审意见
  result.value.[N].close_comment
    string    闭环意见
  result.value.[N].reviewer
    string    评审人
  result.value.[N].creation_date
    string    评审创建时间
  result.value.[N].creation_date_timestamp
    integer    评审创建时间时间戳
  result.value.[N].close_user_ids.[N].id
    string    ID
  result.value.[N].close_user_ids.[N].name
    string    名称
  result.value.[N].actual_close_person
    string    实际闭环人
  result.value.[N].status
    string    评审状态
  result.value.[N].close_date
    string    评审闭环时间
  result.value.[N].close_date_timestamp
    integer    评审闭环时间时间戳
  result.value.[N].expect_close_date
    string    期望闭环时间
  result.value.[N].expect_close_date_timestamp
    integer    期望闭环时间时间戳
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "actual_close_person": "z000001",
        "close_comment": "通过",
        "close_date": "2022-10-31 00:00:00",
        "close_date_timestamp": 1660617231016,
        "close_user_ids": [
          "z000001",
          "z000002"
        ],
        "comment": "建议修改用例名称",
        "creation_date": "2022-10-31 00:00:00",
        "creation_date_timestamp": 1660617231016,
        "expect_close_date": "2022-10-31",
        "expect_close_date_timestamp": 1660617231016,
        "reviewer": "z000001",
        "status": "1",
        "testcase_last_modified": "2022-11-01 00:00:00",
        "testcase_last_modified_timestamp": 1660617231016,
        "testcase_name": "用例1",
        "testcase_number": "用例1",
        "testcase_stage": "1",
        "testcase_uri": "63dasd3baf",
        "uri": "63dasd3bad",
        "version_name": "BaseLine",
        "version_uri": "63dasd3baf"
      }
    ]
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
