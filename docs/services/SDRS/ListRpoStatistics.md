# ListRpoStatistics

查询当前租户大屏显示中，资源的RPO超标趋势记录列表。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resource/rpo-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    结束时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  --limit
    optional    integer    query    每次请求返回结果个数限制，取值范围为[0,1000]的正整数，默认值为1000。
  --offset
    optional    integer    query    每次请求开始的下标，即偏移量，默认值为0。offset必须为数字，不能为负数。
  --resource_type
    optional    string    query    资源类型。replication：表示查询复制对的RPO超标趋势记录。
  --start_time
    optional    string    query    开始时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
```

## 请求示例

1. 执行 `hcloud SDRS ListRpoStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListRpoStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "resource_type": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud SDRS ListRpoStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_rpo_statistics.[N].id
    string    资源的RPO超标趋势记录id。
  resource_rpo_statistics.[N].point_time
    string    资源的RPO超标趋势记录打点时间。默认格式为："yyyy-MM-dd HH:mm"。
  resource_rpo_statistics.[N].resource_num
    integer    RPO超标的资源个数。
  resource_rpo_statistics.[N].resource_type
    string    RPO超标的资源类型。replication：表示查询复制对的RPO超标趋势记录。
  resource_rpo_statistics.[N].created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  resource_rpo_statistics.[N].updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  count
    integer    列表中包含的资源的RPO超标趋势记录个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "resource_rpo_statistics": [
    {
      "created_at": "2019-01-21 01:15:00.916",
      "id": "c5f38ca9-a2e0-4c4c-aea3-35cb5caccc00",
      "point_time": "2019-01-21 01:15",
      "resource_num": 1,
      "resource_type": "replication",
      "updated_at": "2019-01-21 01:15:00.916"
    },
    {
      "created_at": "2019-01-21 01:14:56.427",
      "id": "1ef74edc-9311-47c8-b092-231e64e11bee",
      "point_time": "2019-01-21 01:10",
      "resource_num": 2,
      "resource_type": "replication",
      "updated_at": "2019-01-21 01:14:56.427"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
