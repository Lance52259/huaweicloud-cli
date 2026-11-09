# ListTaskTestCases

查询用例关联的测试任务列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/{{project_id}}/testcases/tasks/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_index
    optional    integer    body    结束位
  --iterator_uri
    optional    string    body    测试计划uri
  --key_word
    optional    string    body    关键字
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页数量
  --start_index
    optional    integer    body    起始位
  --test_case_uris.[N]
    optional    array<string>    body    用例uri列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTaskTestCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTaskTestCases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_index": 10,
    "iterator_uri": "v8010tftbpust",
    "key_word": "key_word",
    "page_no": 1,
    "page_size": 10,
    "start_index": 1,
    "test_case_uris": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTaskTestCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.related_case_uris.[N]
    array<string>    关联的用例uris
  result.value.not_related_case_uris.[N]
    array<string>    未关联的用例uris
  result.value.case_task_info.[N].test_case_num
    string    用例编号
  result.value.case_task_info.[N].test_case_name
    string    用例名
  result.value.case_task_info.[N].test_case_uri
    string    用例uri
  result.value.case_task_info.[N].task_uri
    string    任务uri
  result.value.case_task_info.[N].task_name
    string    任务名
  result.value.case_task_info.[N].task_num
    string    任务编号
  result.value.case_task_info.[N].task_creator
    string    任务创建人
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
      "case_task_info": [
        {
          "task_creator": "9952355",
          "task_name": "任务名",
          "task_num": "任务编号",
          "task_uri": "1airjquib2",
          "test_case_name": "用例名",
          "test_case_num": "655682",
          "test_case_uri": "1airjquib2"
        }
      ],
      "not_related_case_uris": [
        "1airjquib2"
      ],
      "related_case_uris": [
        "1airjquib2"
      ]
    }
  },
  "server_address": "string",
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
