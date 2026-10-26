# ListCollectionRecords

获取导入任务列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/import-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    optional    integer    query    最大导入时间，UTC标准时间毫秒时间戳
  --id
    optional    string    query    模糊查询：导入任务ID
  --limit
    optional    integer    query    返回个数上限
  --offset
    optional    integer    query    查询偏移量
  --sort
    optional    string    query    排序方式
  --source_type
    optional    string    query    传输方式
  --start_at
    optional    integer    query    最小导入时间，UTC标准时间毫秒时间戳
  --status
    optional    string    query    导入任务状态筛选，支持以逗号分隔填写多个值。最多20个。
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus ListCollectionRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListCollectionRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "id": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "source_type": "value",
    "start_at": 1,
    "status": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus ListCollectionRecords --cli-profile=profileName --cli-jsonInput=request.json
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
    string    -
  payload.list
    array    返回的列表信息
  payload.list.create_at
    integer    导入任务创建时间，UTC标准时间毫秒时间戳
  payload.list.data_source
    string    导入数据路径
  payload.list.dcl_id
    string    导入任务id
  payload.list.id
    string    导入id
  payload.list.project_id
    string    项目id
  payload.list.source_type
    string    传输方式
  payload.list.status
    string    导入任务状态
  payload.list.update_at
    integer    导入任务更新时间，UTC标准时间毫秒时间戳
  payload.list.user_id
    string    用户id
  payload.list.user_name
    string    用户名称
  payload.list.workspace_id
    string    工作空间id
  payload.page_info
    string    分页信息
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
        "create_at": 0,
        "data_source": "string",
        "dcl_id": "string",
        "id": "string",
        "project_id": "string",
        "source_type": "(OBS)对象存储",
        "status": "WAITING_IMPORT(数据待传输)",
        "update_at": 0,
        "user_id": "string",
        "user_name": "string",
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
