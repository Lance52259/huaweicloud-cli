# ShowTopData

获取Top数据

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-top-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    query    结束时间（Unix timestamp），单位：毫秒
  --engine_type
    required    string    query    数据库引擎类型
  --object_type
    required    string    query    库表对象类型
  --keyword
    optional    string    query    关键字
  --node_id
    optional    string    query    节点ID
  --order
    optional    string    query    排序方式
  --order_by
    optional    string    query    排序字段
  --page_num
    optional    integer    query    页数
  --page_size
    optional    integer    query    页大小
```

## 请求示例

1. 执行 `hcloud DAS ShowTopData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowTopData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "engine_type": "value",
    "keyword": "value",
    "node_id": "value",
    "object_type": "value",
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1
  }
}
```

```bash
hcloud DAS ShowTopData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_data_list.[N].db_name
    string    库名
  top_data_list.[N].table_name
    string    表名
  top_data_list.[N].file
    number    物理文件大小，单位MB
  top_data_list.[N].data
    number    数据空间，单位MB
  top_data_list.[N].free
    number    碎片空间，单位MB
  top_data_list.[N].free_rate
    number    碎片率
  top_data_list.[N].index
    number    索引空间，单位MB
  top_data_list.[N].rows_count
    number    行数
  top_data_list.[N].time
    number    采集时间（Unix timestamp），单位：毫秒
  top_data_list.[N].growth
    number    增长量，单位MB
  total_count
    integer    总数
  collect_timestamp
    integer    采集时间（Unix timestamp），单位：毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
