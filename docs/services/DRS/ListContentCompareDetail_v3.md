# ListContentCompareDetail

查询内容对比详情

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/content-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --compare_job_id
    required    string    path    对比任务ID。
  --job_id
    required    string    path    任务ID。
  --db_name
    optional    string    query    源库名称。
  --limit
    optional    integer    query    每页显示的条目数量，最大值1000。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
  --target_db_name
    optional    string    query    目标库名称。
  --type
    optional    string    query    类型。
    compare：对比
    unCompare：无法对比
```

## 请求示例

1. 执行 `hcloud DRS ListContentCompareDetail/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListContentCompareDetail/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "compare_job_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "target_db_name": "value",
    "type": "value"
  }
}
```

```bash
hcloud DRS ListContentCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    对比数量
  content_compare_result_infos.[N].source_db
    string    源库名称。
  content_compare_result_infos.[N].target_db
    string    目标库名称。
  content_compare_result_infos.[N].source_table_name
    string    源库的表名称。
  content_compare_result_infos.[N].target_table_name
    string    目标库名称。
  content_compare_result_infos.[N].source_row_num
    integer    源库表行数。
  content_compare_result_infos.[N].target_row_num
    integer    目标库表行数。
  content_compare_result_infos.[N].difference_row_num
    integer    源库的表和目标库的表的差异值。
  content_compare_result_infos.[N].line_compare_result
    boolean    行对比结果。
    - true：一致
    - false：不一致
  content_compare_result_infos.[N].content_compare_result
    boolean    内容对比结果。
    - true：一致
    - false：不一致
  content_compare_result_infos.[N].message
    string    附加信息。
  content_compare_result_infos.[N].compare_line_config_filter
    string    行过滤配置条件
  content_compare_result_infos.[N].status
    integer    全量比对状态。
    -1：对比中
    -2：已完成
    -3：待对比
    -4：已取消
  content_compare_result_infos.[N].complete_shard_count
    integer    已对比分片数。
  content_compare_result_infos.[N].total_shard_count
    integer    总分片数。
  content_compare_result_infos.[N].progress
    number    比对进度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content_compare_result_infos": [
    {
      "complete_shard_count": 21,
      "content_compare_result": true,
      "difference_row_num": 0,
      "line_compare_result": true,
      "progress": 100,
      "source_db": "db2",
      "source_row_num": 2434882,
      "source_table_name": "tb2",
      "status": 2,
      "target_db": "db2",
      "target_row_num": 2434882,
      "target_table_name": "tb2",
      "total_shard_count": 21
    },
    {
      "complete_shard_count": 21,
      "content_compare_result": true,
      "difference_row_num": 0,
      "line_compare_result": true,
      "progress": 100,
      "source_db": "db1",
      "source_row_num": 1,
      "source_table_name": "tb1",
      "status": 2,
      "target_db": "db1",
      "target_row_num": 1,
      "target_table_name": "tb1",
      "total_shard_count": 21
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of jobId is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
