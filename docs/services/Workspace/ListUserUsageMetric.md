# ListUserUsageMetric

查询用户使用统计信息;
最多查询30天内的数据;

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/metrics/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    query    查询截止时间(0时区)。
  --start_time
    required    string    query    查询起始时间(0时区)。
  --domain
    optional    string    query    域名
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    limit范围[1-100],默认值0。
  --offset
    optional    integer    query    查询的偏移量,默认值0。
  --sort_field
    optional    string    query    按照指标进行排序
    * `user_usage` -  按照用户使用时长排序
  --sort_type
    optional    string    query    按照指标进行排序的方向;需配合sort_field一起使用
    * `DESC` - 降序返回数据
    * `ASC` -  升序返回数据
  --usage_max_hours
    optional    integer    query    使用时长最大值
    usage_min_hours和usage_max_hours同时存在时,usage_max_hours必须大于等于usage_min_hours
  --usage_min_hours
    optional    integer    query    使用时长最小值。
  --username
    optional    string    query    用户名(模糊匹配)。
```

## 请求示例

1. 执行 `hcloud Workspace ListUserUsageMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUserUsageMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "usage_max_hours": 1,
    "usage_min_hours": 1,
    "username": "value"
  }
}
```

```bash
hcloud Workspace ListUserUsageMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].username
    string    用户名称。
  items.[N].enterprise_project_id
    string    企业项目ID。
  items.[N].metric.[N].metric_name
    string    指标名称。
  items.[N].metric.[N].metric_value
    number    指标值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "metric": [
        {
          "metric_name": "desktop_state",
          "metric_value": 10
        }
      ],
      "username": "xxxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
