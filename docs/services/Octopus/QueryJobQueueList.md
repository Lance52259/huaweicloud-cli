# QueryJobQueueList

查询排队作业列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/queuing-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_type
    required    string    query    队列类型
  --data_id
    optional    string    query    -
  --job_id
    optional    integer    query    作业id
  --job_type
    optional    string    query    内部作业类型
  --limit
    optional    integer    query    返回个数上限
  --offset
    optional    integer    query    查询偏移量
  --output_type
    optional    string    query    输出类型
  --processor_name
    optional    string    query    算子名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus QueryJobQueueList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus QueryJobQueueList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "data_id": "value",
    "job_id": 1,
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "output_type": "value",
    "processor_name": "value",
    "queue_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus QueryJobQueueList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.list
    array    队列列表
  payload.list.data_id
    string    数据id
  payload.list.id
    integer    id
  payload.list.job_id
    integer    作业id
  payload.list.job_type
    string    内部作业类型
  payload.list.output_type
    string    输出类型(内部作业队列不返回)
  payload.list.priority
    integer    优先级
  payload.list.processor_id
    integer    算子id(内部作业队列不返回)
  payload.list.processor_name
    string    算子名称(内部作业队列不返回)
  payload.list.project_id
    string    项目id
  payload.list.queue_type
    string    队列类型
  payload.list.rank_stamp
    integer    排序时间戳
  payload.list.resource_spec
    string    资源规格
  payload.list.source
    string    来源(内部作业队列不返回)
  payload.list.workspace_id
    string    工作空间id
  payload.page_info
    string    -
  payload.page_info.limit
    integer    返回个数上限
  payload.page_info.offset
    integer    查询偏移量
  payload.page_info.total
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "list": [
      {
        "data_id": "string",
        "id": 0,
        "job_id": 0,
        "job_type": "PACKAGE_IMPORT(数据包导入)",
        "output_type": "string",
        "priority": 0,
        "processor_id": 0,
        "processor_name": "string",
        "project_id": "string",
        "queue_type": "PROCESSOR(算子作业)",
        "rank_stamp": 0,
        "resource_spec": "string",
        "source": "string",
        "workspace_id": "string"
      }
    ],
    "page_info": {
      "limit": 0,
      "offset": 0,
      "total": 0
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
