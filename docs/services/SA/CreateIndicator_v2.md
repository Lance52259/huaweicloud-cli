# CreateIndicator

创建指标（仅支持华东-上海一使用）

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace id
  --data_object.confidence
    optional    integer    body    置信度
  --data_object.create_time
    optional    string    body    Create time
  --data_object.data_object.indicator_type.category
    optional    string    body    category
  --data_object.data_object.indicator_type.id
    optional    string    body    id
  --data_object.data_object.indicator_type.indicator_type
    optional    string    body    indicator_type
  --data_object.data_object.indicator_type.layoutId
    optional    string    body    layoutId
  --data_object.data_object.value
    optional    string    body    值，如：ip url domain等
  --data_object.data_source.domain_id
    optional    string    body    Id value
  --data_object.data_source.product_feature
    optional    string    body    Id value
  --data_object.data_source.product_name
    optional    string    body    Id value
  --data_object.data_source.project_id
    optional    string    body    Id value
  --data_object.data_source.region_id
    optional    string    body    Id value
  --data_object.data_source.source_type
    optional    integer    body    current page count
  --data_object.dataclass.id
    optional    string    body    唯一标识ID
  --data_object.dataclass.name
    optional    string    body    唯一标识ID
  --data_object.dataclass_id
    optional    string    body    数据类ID
  --data_object.defanged
    optional    boolean    body    是否失效
  --data_object.environment.domain_id
    optional    string    body    Id value
  --data_object.environment.project_id
    optional    string    body    Id value
  --data_object.environment.region_id
    optional    string    body    Id value
  --data_object.environment.vendor_type
    optional    string    body    The name, display only
  --data_object.first_report_time
    optional    string    body    Create time
  --data_object.granular_marking
    optional    string    body    粒度（保密等级），由高到低：1（首次发现）、2（自产数据）、3（需购买）、4（外网直接查询）
  --data_object.id
    optional    string    body    指标ID
  --data_object.indicator_type.category
    optional    string    body    category
  --data_object.indicator_type.id
    optional    string    body    id
  --data_object.indicator_type.indicator_type
    optional    string    body    indicator_type
  --data_object.indicator_type.layoutId
    optional    string    body    layoutId
  --data_object.labels
    optional    string    body    标签
  --data_object.last_report_time
    optional    string    body    Update time
  --data_object.layout_id
    optional    string    body    布局ID
  --data_object.name
    optional    string    body    指标名称
  --data_object.project_id
    optional    string    body    Project id value
  --data_object.status
    optional    string    body    状态
  --data_object.type
    optional    string    body    类型（SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE）
  --data_object.update_time
    optional    string    body    Update time
  --data_object.value
    optional    string    body    值
  --data_object.verdict
    optional    string    body    威胁度
  --data_object.workspace_id
    optional    string    body    workspace id
  --format_version
    optional    integer    body    版本号
  --name
    optional    string    body    指标名称
  --trigger_flag
    optional    boolean    body    触发标志
  --type
    optional    string    body    类型（SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CreateIndicator/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreateIndicator/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_object": {
      "confidence": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_object": {
        "indicator_type": {
          "category": "ipv4",
          "id": "ab814b2dfab9fe8c0676587301a636d3",
          "indicator_type": "indicator_type",
          "layoutId": "0a80be98-1179-3d53-b33f-4c2929f35034"
        },
        "value": "ip"
      },
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 3
      },
      "dataclass": {
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "name": "名称"
      },
      "dataclass_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "defanged": true,
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "MyXXX"
      },
      "first_report_time": "2021-01-30T23:00:00Z+0800",
      "granular_marking": "1",
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "indicator_type": {
        "category": "ipv4",
        "id": "ab814b2dfab9fe8c0676587301a636d3",
        "indicator_type": "indicator_type",
        "layoutId": "0a80be98-1179-3d53-b33f-4c2929f35034"
      },
      "labels": "OPEN",
      "last_report_time": "2021-01-30T23:00:00Z+0800",
      "layout_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "name": "指标名称",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "status": "OPEN",
      "type": "DATA_SOURCE",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "value": "{}",
      "verdict": "BLACK",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    },
    "format_version": 1,
    "name": "指标名称",
    "trigger_flag": false,
    "type": "DATA_SOURCE"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA CreateIndicator/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
