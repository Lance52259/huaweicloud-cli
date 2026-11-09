# DisableFlowLog

关闭流日志

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs/{{flow_log_id}}/disable`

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
```

## 请求示例

```bash
hcloud ER DisableFlowLog --cli-profile=profileName --project_id=value --er_id=value --flow_log_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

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

### 成功响应示例（HTTP 202）

```json
{
  "flow_log": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "ER流日志",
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
