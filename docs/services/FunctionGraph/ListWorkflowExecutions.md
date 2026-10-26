# ListWorkflowExecutions

获取指定函数流执行实例列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    函数工作流ID
  --end_time
    optional    string    query    查询开始时间，UTC时间。若终止时间未填写，以起始时间后退3天未终止时间。若均未填写，默认查询最近3天数据。
  --limit
    optional    integer    query    分页查询，每页显示的条目数量，最大数量200，超过200后只返回200
  --offset
    optional    integer    query    分页查询，分页的偏移量，默认值为0
    offset小于0时，按照0处理
  --start_time
    optional    string    query    查询开始时间，UTC时间。若起始时间未填写，以终止时间前推3天为起始时间
  --status
    optional    string    query    需要过滤的流程实例状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph ListWorkflowExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListWorkflowExecutions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph ListWorkflowExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  executions.[N].workflow_id
    string    流程定义ID
  executions.[N].workflow_urn
    string    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  executions.[N].execution_id
    string    流程执行实例ID
  executions.[N].status
    string    流程实例执行状态
  executions.[N].begin_time
    string    流程实例创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  executions.[N].end_time
    string    流程实例结束时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  executions.[N].last_update_time
    string    流程实例上次更新时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  executions.[N].created_by
    string    流程实例创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
