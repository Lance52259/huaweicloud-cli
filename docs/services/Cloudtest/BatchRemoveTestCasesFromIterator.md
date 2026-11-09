# BatchRemoveTestCasesFromIterator

从迭代中批量移除用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`DELETE /GT3KServer/v4/iterators/{{iterator_id}}/testcases/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iterator_id
    required    string    path    迭代uri
  --case_list.[N].id
    optional    string    body    用例id
  --case_list.[N].type
    optional    string    body    用例类型, 对应ServiceType
  --iterator_uri
    optional    string    body    迭代Uri
  --project_uuid
    optional    string    body    项目id
  --remove_associate_issue
    optional    boolean    body    是否移除关联的issue
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest BatchRemoveTestCasesFromIterator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchRemoveTestCasesFromIterator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "case_list": [
      {
        "id": "v8010tftcv88v",
        "type": "0"
      }
    ],
    "iterator_uri": "v8010tftcv88v",
    "project_uuid": "ab7e0beacc35468da8e265b43404296e",
    "remove_associate_issue": false
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest BatchRemoveTestCasesFromIterator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.id
    string    操作的id, 由projectUuid + - + iteratorUri + - + caseId 组成
  result.value.name
    string    操作名称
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
      "id": "ce2c1a8678dd4d59b9e00dee5611cdc8-001tbaq6a32-003tb50sf43......",
      "name": "removeCaseByIdBatchTask"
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
