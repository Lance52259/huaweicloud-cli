# ListFlowLogs

查询企业路由器实例下的流日志列表

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_id
    optional    array    query    连接对应的资源ID列表
  --resource_type
    optional    string    query    采集的资源类型
  --sort_dir
    optional    array    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key
    optional    array    query    按关键字排序，默认按照id排序，可选值:id|name|state
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ListFlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListFlowLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_id": [
      "value1"
    ],
    "resource_type": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER ListFlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flow_logs.[N].id
    string    流日志ID
  flow_logs.[N].name
    string    流日志名称
  flow_logs.[N].description
    string    流日志描述
  flow_logs.[N].project_id
    string    流日志任务创建者项目ID
  flow_logs.[N].resource_type
    string    采集的资源类型:attachment
  flow_logs.[N].resource_id
    string    采集的资源ID
  flow_logs.[N].log_group_id
    string    日志组ID
  flow_logs.[N].log_stream_id
    string    日志流ID
  flow_logs.[N].log_store_type
    string    流日志存储类型
  flow_logs.[N].log_aggregation_interval
    integer    日志聚合时间，单位s，取值范围：60-600
  flow_logs.[N].created_at
    string    创建时间
  flow_logs.[N].updated_at
    string    更新时间
  flow_logs.[N].state
    string    日志资源状态:pending|available|modifying|deleting|deleted|failed
  flow_logs.[N].enabled
    boolean    日志开关:true|false
  request_id
    string    请求ID
  total_count
    integer    总计数量
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页
  page_info.current_count
    integer    当前列表中资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_logs": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "ER流日志",
      "domain_id": "0605767a9980d5762fbcc00b3537e757",
      "enabled": true,
      "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
      "log_aggregation_interval": 600,
      "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
      "log_store_type": "LTS",
      "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
      "name": "flow_log",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "resource_type": "attachment",
      "state": "available",
      "updated_at": "2022-03-11T15:13:31Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
