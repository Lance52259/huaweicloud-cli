# ListDataCompareDetail

查询行数对比详情。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/line-detail`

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
    optional    string    query    源数据库名。
  --limit
    optional    integer    query    每页显示的条目数量，最大值1000。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
  --query_tb_name
    optional    string    query    表名过滤关键字。
  --status
    optional    integer    query    对比状态。
    - 0：对比不一致
    - 2：对比一致
    - 3：目标库表不存在
    - 4：对比失败
    - 5：正在对比中
    - 6：等待对比中
    - 7：任务已取消
    - 8：源库为空
    - 9：目标库为空
    - 10：源库和目标库都为空
    - 11：源表不存在
    - 12：目标表不存在
    - 13：原表和目标表都不存在
    - 14：源数据库连接失败
    - 15：目标库数据库连接失败
    - 16：源数据库执行SQL超时
    - 17：目标数据库执行SQL超时
    - 18：源数据库执行SQL错误
    - 19：目标数据库执行SQL错误
    - 20：源库和目标库都不存在
    - 21：源库不存在
    - 22：目标库不存在
    - 23：行数为亿行，未进行对比
    - 27：超时
  --target_db_name
    optional    string    query    目标数据库名。
  --type
    optional    string    query    类型。
    - compare：查询正常对比的项
    - unCompare：查询无法对比的项
```

## 请求示例

1. 执行 `hcloud DRS ListDataCompareDetail/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListDataCompareDetail/v3 --skeleton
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
    "query_tb_name": "value",
    "status": 1,
    "target_db_name": "value",
    "type": "value"
  }
}
```

```bash
hcloud DRS ListDataCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    对比数量
  table_line_compare_result_infos.[N].source_table_name
    string    源库表名称
  table_line_compare_result_infos.[N].source_row_num
    integer    源库表行数
  table_line_compare_result_infos.[N].target_table_name
    string    目标库表名称
  table_line_compare_result_infos.[N].target_row_num
    integer    目标库表行数
  table_line_compare_result_infos.[N].difference_row_num
    integer    行数差异值
  table_line_compare_result_infos.[N].status
    integer    对比状态。
    - 0：对比不一致
    - 2：对比一致
    - 3：目标库表不存在
    - 4：对比失败
    - 5：正在对比中
    - 6：等待对比中
    - 7：任务已取消
    - 8：源库为空
    - 9：目标库为空
    - 10：源库和目标库都为空
    - 11：源表不存在
    - 12：目标表不存在
    - 13：原表和目标表都不存在
    - 14：源数据库连接失败
    - 15：目标库数据库连接失败
    - 16：源数据库执行SQL超时
    - 17：目标数据库执行SQL超时
    - 18：源数据库执行SQL错误
    - 19：目标数据库执行SQL错误
    - 20：源库和目标库都不存在
    - 21：源库不存在
    - 22：目标库不存在
    - 23：行数为亿行，未进行对比
    - 27：超时
  table_line_compare_result_infos.[N].compare_line_config_filter
    string    行过滤配置条件
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "table_line_compare_result_infos": [
    {
      "difference_row_num": 0,
      "source_row_num": 2434882,
      "source_table_name": "tb2",
      "status": 2,
      "target_row_num": 2434882,
      "target_table_name": "tb2"
    },
    {
      "difference_row_num": 0,
      "source_row_num": 1,
      "source_table_name": "tb1",
      "status": 2,
      "target_row_num": 1,
      "target_table_name": "tb1"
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
