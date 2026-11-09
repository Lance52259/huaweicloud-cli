# UpdateFlowLog

更新流日志基本信息

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs/{{flow_log_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --flow_log_id
    required    string    path    流日志ID
  --description
    optional    string    body    -
  --name
    optional    string    body    流日志名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER UpdateFlowLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateFlowLog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string"
  },
  "path": {
    "er_id": "value",
    "flow_log_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER UpdateFlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flow_log.id
    string    流日志ID
  flow_log.name
    string    流日志名称
  flow_log.description
    string    流日志描述
  flow_log.project_id
    string    流日志任务创建者项目ID
  flow_log.resource_type
    string    采集的资源类型:attachment
  flow_log.resource_id
    string    采集的资源ID
  flow_log.log_group_id
    string    日志组ID
  flow_log.log_stream_id
    string    日志流ID
  flow_log.log_store_type
    string    流日志存储类型
  flow_log.log_aggregation_interval
    integer    日志聚合时间，单位s，取值范围：60-600
  flow_log.created_at
    string    创建时间
  flow_log.updated_at
    string    更新时间
  flow_log.state
    string    日志资源状态:pending|available|modifying|deleting|deleted|failed
  flow_log.enabled
    boolean    日志开关:true|false
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_log": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "flow log update test",
    "enabled": true,
    "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
    "log_aggregation_interval": 600,
    "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
    "log_store_type": "LTS",
    "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
    "name": "flow_log_update",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "6f83b848-8331-4271-ac0c-ef94b7686402",
    "resource_type": "attachment",
    "state": "available",
    "updated_at": "2022-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
