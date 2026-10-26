# ShowTaskInstanceEvents

获取子任务中实例的事件

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}/tasks/{{task_name}}/instances/{{instance_name}}/events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --instance_name
    required    string    path    子任务实例名称
  --job_id
    required    string    path    作业id
  --task_name
    required    string    path    子任务名称
  --task_index
    optional    string    query    子任务的并发序号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ShowTaskInstanceEvents/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ShowTaskInstanceEvents/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "instance_name": "value",
    "job_id": "value",
    "project_id": "value",
    "task_name": "value"
  },
  "query": {
    "task_index": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ShowTaskInstanceEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    事件条数
  events.[N].type
    string    任务启动事件类型
  events.[N].count
    integer    任务启动事件发生次数
  events.[N].reason
    string    任务启动事件状态
  events.[N].message
    string    任务启动事件详细信息
  events.[N].first_timestamp
    string    任务启动事件首次上报时间
  events.[N].last_timestamp
    string    任务启动事件末次上报时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "events": [
    {
      "count": 1,
      "first_timestamp": "2021-01-30T02:34:36Z",
      "last_timestamp": "2021-01-30T02:34:36Z",
      "message": "Started container task-2-zqy-test-0218-0-19df0004a000206",
      "reason": "Started",
      "type": "Normal"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
