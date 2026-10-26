# ListIncidentTypes

获取事件的类型列表

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/incidents/types`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --enabled
    optional    boolean    query    是否启用
  --is_built_in
    optional    boolean    query    是否内置
  --layout_name
    optional    string    query    布局名称
  --limit
    optional    integer    query    request limit size
  --name
    optional    string    query    name
  --offset
    optional    integer    query    request offset, from 0
  --order
    optional    string    query    sort order, ASC, DESC.
  --parent_business_code
    optional    string    query    子类类型标识码
  --sortby
    optional    string    query    sort by property, create_time.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA ListIncidentTypes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListIncidentTypes/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "enabled": true,
    "is_built_in": true,
    "layout_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "parent_business_code": "value",
    "sortby": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA ListIncidentTypes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    array    Response of dataclass detail
  data.business_code
    string    类型标识码
  data.dataclass_id
    string    dataclass id.
  data.description
    string    The description, display only
  data.enabled
    boolean    If is enabled, false for disenabled, true for enabled
  data.id
    string    Id value
  data.is_built_in
    boolean    是否内置
  data.layout_id
    string    布局ID
  data.layout_name
    string    The name, display only
  data.name
    string    The name, display only
  data.parent_business_code
    string    类型标识码
  data.parent_name
    string    The name, display only
  data.project_id
    string    Project id value
  data.sla
    integer    sla
  data.workspace_id
    string    workspace id
  message
    string    Error message
  page
    integer    current page count
  size
    integer    current page size
  total
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": [
    {
      "business_code": "string",
      "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "description": "This my XXXX",
      "enabled": true,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "is_built_in": true,
      "layout_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "layout_name": "MyXXX",
      "name": "MyXXX",
      "parent_business_code": "string",
      "parent_name": "MyXXX",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "sla": 6400,
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    }
  ],
  "message": "Error message",
  "page": 3,
  "size": 10,
  "total": 41
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
