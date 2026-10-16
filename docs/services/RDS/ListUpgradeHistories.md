# ListUpgradeHistories

查询实例大版本升级历史信息。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/major-version/upgrade-histories`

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
  --order
    optional    string    query    排序方式。
    DESC，降序。
    ASC，升序。
    默认降序。
  --sort_field
    optional    string    query    排序字段。
    start_time 开始时间。
    end_time 结束时间。
    默认开始时间。
```

## 请求示例

1. 执行 `hcloud RDS ListUpgradeHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListUpgradeHistories --skeleton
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
    "order": "value",
    "sort_field": "value"
  }
}
```

```bash
hcloud RDS ListUpgradeHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"total_count\": 1,\n\t\" upgrade_reports\": [\n\t\t{\n\t\t\t\"id\": \"1a8fda5a-17a6-ebc4-bf1f-97ae837f432b\",\n\t\t\t\"start_time\": \"2023-03-06T02:45:49+0800\",\n\t\t\t\"end_time\": \"2023-03-06T02:50:49+0800\",\n\t\t\t\"src_instance_id\": \"dccacebb7b884ee18bc5c02c918ef2b0in03\",\n\t\t\t\"src_database_version\": \"13.9\",\n\t\t\t\"dst_instance_id\": \"6b5750504be1403191c4f00e4ffaee5ein03\",\n\t\t\t\"dst_database_version\": \"14.6\",\n\t\t\t\"result\": \"success\",\n\t\t\t\"is_private_ip_changed\": true,\n\t\t\t\"private_ip_change_time\": \"2023-03-06T03:10:49+0800\",\n\t\t\t\"statistics_collection_mode\": \"before_change_private_ip\",\n\t\t\t\"detail\": \"2023-03-06 18:33:26 --- pg_upgrade upgrade task \t\t \t begin\"\n\t\t}\n\t]\n}"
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
