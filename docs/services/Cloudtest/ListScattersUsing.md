# ListScattersUsing

查询仪表盘散点图数据

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/projects/{{service_id}}/dashboards/scatters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --end_time
    optional    integer    body    查询结束时间
  --page_num
    optional    integer    body    分页参数，页码
  --page_size
    optional    integer    body    分页参数，每页大小
  --start_time
    optional    integer    body    查询开始时间
  --task_ids.[N]
    optional    array<string>    body    任务Id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListScattersUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListScattersUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1719218178292,
    "page_num": 0,
    "page_size": 0,
    "start_time": 1719214578292,
    "task_ids": [
      {}
    ]
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListScattersUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].case_id
    string    用例ID
  list.[N].case_name
    string    用例名称
  list.[N].end_time
    integer    用例结束时间
  list.[N].error_reason
    string    用例状态
  list.[N].response_time
    integer    用例响应时间
  list.[N].service_id
    string    服务ID
  list.[N].service_name
    string    服务名称
  list.[N].start_time
    integer    用例开始时间
  list.[N].state
    string    用例状态
  list.[N].sub_task_id
    string    子任务ID
  list.[N].tag_id
    string    已废弃
  list.[N].tag_name
    string    已废弃
  list.[N].task_case_id
    string    任务和用例关联关系的ID
  list.[N].task_id
    string    任务ID
  list.[N].task_name
    string    任务名称
  list.[N].task_type_id
    string    任务类型，1=拨测，2=冒烟，4=部署测试，5=小网拨测
  list.[N].test_suite_type
    integer    测试套类型
  page_num
    integer    页码
  page_size
    integer    分页大小
  total_page
    integer    总页数
  total_size
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "case_id": "string",
      "case_name": "string",
      "end_time": 0,
      "error_reason": "string",
      "response_time": 0,
      "service_id": "string",
      "service_name": "string",
      "start_time": 0,
      "state": "string",
      "sub_task_id": "string",
      "tag_id": "string",
      "tag_name": "string",
      "task_case_id": "string",
      "task_id": "string",
      "task_name": "string",
      "task_type_id": "string",
      "test_suite_type": 0
    }
  ],
  "page_num": 1,
  "page_size": 10,
  "total_page": 1,
  "total_size": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
