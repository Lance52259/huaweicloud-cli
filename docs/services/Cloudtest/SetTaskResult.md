# SetTaskResult

设置测试套结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_uuid}}/tasks/{{task_uri}}/results`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    path    项目id
  --task_uri
    required    string    path    任务uri
  --description
    optional    string    body    描述
  --release_dev
    optional    string    body    发布版本号
  --result_code
    optional    string    body    结果Code
  --status_code
    optional    string    body    状态Code
  --test_result_uri
    optional    string    body    任务执行结果Uri
  --version_uri
    optional    string    body    分支/迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest SetTaskResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest SetTaskResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "描述",
    "release_dev": "版本号01",
    "result_code": "1",
    "status_code": "1",
    "test_result_uri": "4sdawdfsd82e",
    "version_uri": "4123123sfsd82e"
  },
  "path": {
    "project_uuid": "value",
    "task_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest SetTaskResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error;
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    结果URI
  result.value.name
    string    测试套名称
  result.value.task_uri
    string    任务uri
  result.value.description
    string    描述
  result.value.owner
    string    责任人
  result.value.owner_name
    string    责任人名称
  result.value.release_dev
    string    发布版本号
  result.value.version_uri
    string    分支/迭代uri
  result.value.creator
    string    创建人id
  result.value.creator_name
    string    创建人名称
  result.value.create_time
    string    创建时间
  result.value.create_time_timestamp
        创建时间时间戳
  result.value.updator
    string    更新人
  result.value.updator_name
    string    更新人名称
  result.value.update_time
    string    更新人名称
  result.value.update_time_timestamp
        更新时间时间戳
  result.value.start_time
    string    开始时间
  result.value.start_time_timestamp
        开始时间时间戳
  result.value.end_time
    string    结束时间
  result.value.end_time_timestamp
        开始时间时间戳
  result.value.result_code
        执行结果Code
  result.value.result_name
    string    测试结果名称
  result.value.finish_flg
        测试任务是否执行完成（0：未完成，1：已完成）
  result.value.project_uuid
    string    项目id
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
    string    本次请求的受理的服务地址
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
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
