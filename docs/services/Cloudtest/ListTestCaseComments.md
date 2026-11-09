# ListTestCaseComments

查询用例评论

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/{{project_id}}/testcases/{{testcase_id}}/comments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --testcase_id
    required    string    path    用例uri
  --page_no
    required    integer    query    页数
  --page_size
    required    integer    query    页数大小
  --version_uri
    optional    string    query    分支或者测试计划uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestCaseComments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestCaseComments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "testcase_id": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestCaseComments --cli-profile=profileName --cli-jsonInput=request.json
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
    string    -
  result.value.[N].creator
    string    -
  result.value.[N].comment
    string    -
  result.value.[N].notifier.[N]
    array<string>    -
  result.value.[N].test_case_uri
    string    -
  result.value.[N].create_time
    string    -
  result.value.[N].create_time_timestamp
    integer    创建时间时间戳
  result.value.[N].update_time
    string    -
  result.value.[N].update_time_timestamp
    integer    更新时间时间戳
  result.value.[N].project_uuid
    string    -
  result.value.[N].version_uri
    string    -
  result.value.[N].display_name
    string    -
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
    "value": [
      {
        "comment": "string",
        "create_time": "string",
        "create_time_timestamp": 1660617231016,
        "creator": "string",
        "display_name": "string",
        "notifier": [
          "string"
        ],
        "project_uuid": "string",
        "test_case_uri": "string",
        "update_time": "string",
        "update_time_timestamp": 1660617231016,
        "uri": "string",
        "version_uri": "string"
      }
    ]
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
