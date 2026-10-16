# ListFlowLogs

查询企业路由器实例下的流日志列表

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --resource_id.[N]
    optional    array<string>    query    连接对应的资源ID列表
  --resource_type
    optional    string    query    采集的资源类型
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key.[N]
    optional    array<string>    query    按关键字排序，默认按照id排序，可选值:id|name|state
```

## 请求示例

1. 执行 `hcloud ER ListFlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListFlowLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id.[N]": [
      "value1"
    ],
    "resource_type": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListFlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
