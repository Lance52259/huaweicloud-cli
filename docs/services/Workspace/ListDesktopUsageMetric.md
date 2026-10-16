# ListDesktopUsageMetric

查询桌面使用统计信息;
云服务每天凌晨02:00进行聚合运算前一天00:00:00~23:59:59的使用时长,并将周期范围内的数据聚合到周期边界上
跨天的记录会按照统计周期进行计算
假设一天内桌面登录多次，09:00~12:00,13:00~21:00,22:00~01:00(次日):
则当天的累计使用时长数据会被汇聚到23:59:59这个点;总使用时长为 3hours(09:00~12:00)+8hours(13:00~21:00)+2hours(22:00~00:00)
仅能查询最近180天已进行汇聚计算的数据

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/metrics/desktops`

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
    required    string    query    查询起始时间(0时区)
    云服务每天凌晨02:00进行聚合运算前一天00:00:00~23:59:59的使用时长,并将周期范围内的数据聚合到周期边界上
    跨天的记录会按照统计周期进行计算
    假设一天内桌面登录多次，09:00~12:00,13:00~21:00,22:00~01:00(次日):
    则当天的累计使用时长数据会被汇聚到23:59:59这个点;总使用时长为 3hours(09:00~12:00)+8hours(13:00~21:00)+2hours(22:00~00:00)
    如果查询的from-to不足一个周期内，可能造成查询到数据为空；
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    limit范围[1-100],默认值0。
  --max_idle_days
    optional    integer    query    最大空闲天数
    min_idle_days、max_idle_days都非空时,max_idle_days必须大于等于min_idle_days否则可能查询不到数据
  --min_idle_days
    optional    integer    query    最小空闲天数。
  --offset
    optional    integer    query    查询的偏移量,默认值0。
  --resource_id
    optional    string    query    资源ID(精确匹配)。
  --resource_name
    optional    string    query    资源名称(模糊匹配)。
  --sort_field
    optional    string    query    按照指标进行排序
    * `desktop_usage` -  按照桌面使用时长排序
    * `desktop_idle_duration` -  按照桌面空闲周期排序
  --sort_type
    optional    string    query    按照指标进行排序的方向;需配合sort_field一起使用
    * `DESC` - 降序返回数据
    * `ASC` -  升序返回数据
  --usage_max_hours
    optional    integer    query    使用时长(hour)最大值(必须大于等于usage_min_hours)。
  --usage_min_hours
    optional    integer    query    使用时长(hour)最小值。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopUsageMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopUsageMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "max_idle_days": 1,
    "min_idle_days": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_name": "value",
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "usage_max_hours": 1,
    "usage_min_hours": 1
  }
}
```

```bash
hcloud Workspace ListDesktopUsageMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].resource_id
    string    桌面ID。
  items.[N].resource_pool_id
    string    桌面池ID(仅桌面池中的桌面存在该字段)。
  items.[N].resource_pool_name
    string    桌面池名称(仅桌面池中的桌面存在该字段)。
  items.[N].resource_name
    string    桌面名称。
  items.[N].enterprise_project_id
    string    企业项目ID。
  items.[N].machine_sid
    string    虚机sid
  items.[N].latest_connect_username
    string    最近一个登录的用户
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
      "resource_id": "xxx-xxx-xxx",
      "resource_name": "xxxx",
      "resource_pool_id": "xxx-xxx-xxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
