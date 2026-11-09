# UpdateIndicator

更新指标（仅支持华东-上海一使用）

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators/{{indicator_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --indicator_id
    required    string    path    ID of indicator
  --workspace_id
    required    string    path    workspace id
  --data_object.indicator_type.category
    optional    string    body    category
  --data_object.indicator_type.id
    optional    string    body    id
  --data_object.indicator_type.indicator_type
    optional    string    body    indicator_type
  --data_object.indicator_type.layoutId
    optional    string    body    layoutId
  --data_object.value
    optional    string    body    值，如：ip url domain等
  --trigger_flag
    optional    boolean    body    触发标志
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA UpdateIndicator/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA UpdateIndicator/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_object": {
      "indicator_type": {
        "category": "ipv4",
        "id": "ab814b2dfab9fe8c0676587301a636d3",
        "indicator_type": "indicator_type",
        "layoutId": "0a80be98-1179-3d53-b33f-4c2929f35034"
      },
      "value": "ip"
    },
    "trigger_flag": false
  },
  "path": {
    "indicator_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA UpdateIndicator/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    string    -
  data.create_time
    string    Create time
  data.data_object
    string    -
  data.data_object.indicator_type
    object    指标类型统计数据
  data.data_object.indicator_type.category
    string    category
  data.data_object.indicator_type.id
    string    id
  data.data_object.indicator_type.indicator_type
    string    indicator_type
  data.data_object.indicator_type.layoutId
    string    layoutId
  data.data_object.value
    string    值，如：ip url domain等
  data.dataclass
    string    -
  data.dataclass.id
    string    唯一标识ID
  data.dataclass.name
    string    唯一标识ID
  data.dataclass_id
    string    数据类ID
  data.id
    string    指标ID
  data.layout_id
    string    布局ID
  data.name
    string    指标名称
  data.project_id
    string    Project id value
  data.type
    string    类型（SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE）
  data.update_time
    string    Update time
  data.workspace_id
    string    workspace id
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "create_time": "2021-01-30T23:00:00Z+0800",
    "data_object": {
      "indicator_type": "",
      "value": "ip"
    },
    "dataclass": {
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "name": "名称"
    },
    "dataclass_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "layout_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "name": "指标名称",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "type": "DATA_SOURCE",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
  },
  "message": "Error message"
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
