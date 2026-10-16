# ListPublications

查询实例发布信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/replication/publications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --publication_db_name
    optional    string    query    发布数据库名（模糊匹配）
  --publication_name
    optional    string    query    发布名（模糊匹配）
  --subscriber_instance_id
    optional    string    query    订阅实例id
```

## 请求示例

1. 执行 `hcloud RDS ListPublications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListPublications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "publication_db_name": "value",
    "publication_name": "value",
    "subscriber_instance_id": "value"
  }
}
```

```bash
hcloud RDS ListPublications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publications": [
    {
      "id": "da4a33c7-7b36-4a7f-95df-92d72c5669a7",
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "fdd139de-221d-4d18-909f-130e77b5b906"
      },
      "publication_database": "test_db",
      "publication_name": "pub_dbtest0103a",
      "status": "normal",
      "subscription_count": 0,
      "tables": [
        {
          "columns": [
            "id",
            "column1",
            "column2",
            "column3"
          ],
          "filter": {
            "filters": [
              {
                "column": "id",
                "condition": "\u003e",
                "value": "1"
              },
              {
                "column1": "id",
                "condition": "=",
                "value": "test0103a010"
              }
            ],
            "relation": "AND"
          },
          "filter_statement": "WHERE id \u003e '1' AND column1 = 'test0103a010'",
          "schema": "dbo",
          "table_name": "test0103a"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
