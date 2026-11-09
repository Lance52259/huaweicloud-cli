# ListTaskResultsDetail

查询单次测试套执行的详细结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v4/{{project_uuid}}/tasks/{{task_uri}}/results/{{result_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    path    项目id
  --result_uri
    required    string    path    测试任务结果uri
  --task_uri
    required    string    path    任务URI
  --page_no
    required    string    query    当前页数
  --page_size
    required    string    query    每页多少记录
  --result
    optional    string    query    结果过滤条件
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTaskResultsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTaskResultsDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_uuid": "value",
    "result_uri": "value",
    "task_uri": "value"
  },
  "query": {
    "page_no": "value",
    "page_size": "value",
    "result": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTaskResultsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.value.total
        结果数量
  result.value.owner
    string    处理人名称
  result.value.finish_count
        完成测试用例数量统计
  result.value.case_result_statics
    object    用例结果统计信息
  result.value.task_result.uri
    string    结果URI
  result.value.task_result.name
    string    测试套名称
  result.value.task_result.task_uri
    string    任务uri
  result.value.task_result.description
    string    描述
  result.value.task_result.owner
    string    责任人
  result.value.task_result.owner_name
    string    责任人名称
  result.value.task_result.release_dev
    string    发布版本号
  result.value.task_result.version_uri
    string    分支/迭代uri
  result.value.task_result.creator
    string    创建人id
  result.value.task_result.creator_name
    string    创建人名称
  result.value.task_result.create_time
    string    创建时间
  result.value.task_result.create_time_timestamp
        创建时间时间戳
  result.value.task_result.updator
    string    更新人
  result.value.task_result.updator_name
    string    更新人名称
  result.value.task_result.update_time
    string    更新人名称
  result.value.task_result.update_time_timestamp
        更新时间时间戳
  result.value.task_result.start_time
    string    开始时间
  result.value.task_result.start_time_timestamp
        开始时间时间戳
  result.value.task_result.end_time
    string    结束时间
  result.value.task_result.end_time_timestamp
        开始时间时间戳
  result.value.task_result.result_code
        执行结果Code
  result.value.task_result.result_name
    string    测试结果名称
  result.value.task_result.finish_flg
        测试任务是否执行完成（0：未完成，1：已完成）
  result.value.task_result.project_uuid
    string    项目id
  result.value.test_result_list.[N].uri
    string    结果URI
  result.value.test_result_list.[N].name
    string    测试套名称
  result.value.test_result_list.[N].task_uri
    string    任务uri
  result.value.test_result_list.[N].description
    string    描述
  result.value.test_result_list.[N].owner
    string    责任人
  result.value.test_result_list.[N].owner_name
    string    责任人名称
  result.value.test_result_list.[N].release_dev
    string    发布版本号
  result.value.test_result_list.[N].version_uri
    string    分支/迭代uri
  result.value.test_result_list.[N].creator
    string    创建人id
  result.value.test_result_list.[N].creator_name
    string    创建人名称
  result.value.test_result_list.[N].create_time
    string    创建时间
  result.value.test_result_list.[N].create_time_timestamp
        创建时间时间戳
  result.value.test_result_list.[N].updator
    string    更新人
  result.value.test_result_list.[N].updator_name
    string    更新人名称
  result.value.test_result_list.[N].update_time
    string    更新人名称
  result.value.test_result_list.[N].update_time_timestamp
        更新时间时间戳
  result.value.test_result_list.[N].start_time
    string    开始时间
  result.value.test_result_list.[N].start_time_timestamp
        开始时间时间戳
  result.value.test_result_list.[N].end_time
    string    结束时间
  result.value.test_result_list.[N].end_time_timestamp
        开始时间时间戳
  result.value.test_result_list.[N].result_code
        执行结果Code
  result.value.test_result_list.[N].result_name
    string    测试结果名称
  result.value.test_result_list.[N].finish_flg
        测试任务是否执行完成（0：未完成，1：已完成）
  result.value.test_result_list.[N].project_uuid
    string    项目id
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
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "case_result_statics": {},
      "finish_count": "string",
      "owner": "string",
      "task_result": {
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
      "test_result_list": [
        {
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
      ],
      "total": "string"
    }
  },
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
