# ShowScanJobResults

查询指定任务扫描结果

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/scan/job/{{job_id}}/results`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务ID
  --end_time
    optional    string    query    结束时间（预留，待启用）
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
  --start_time
    optional    string    query    起始时间（预留，待启用）
  --type
    optional    string    query    资产类型
```

## 请求示例

1. 执行 `hcloud DSC ShowScanJobResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowScanJobResults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "type": "value"
  }
}
```

```bash
hcloud DSC ShowScanJobResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID
  job_name
    string    任务名
  type
    string    查询资产类型
  db_scan_result.total
    integer    扫描结果总数
  db_scan_result.db_scan_results.[N].task_id
    string    任务ID
  db_scan_result.db_scan_results.[N].db_name
    string    数据库名称
  db_scan_result.db_scan_results.[N].table_id
    string    表ID
  db_scan_result.db_scan_results.[N].table_name
    string    表名称
  db_scan_result.db_scan_results.[N].risk_level
    integer    风险等级
  db_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    匹配到的规则
  db_scan_result.db_scan_results.[N].match_info.[N].column_name
    string    列名
  db_scan_result.db_scan_results.[N].match_info.[N].rule_name
    string    匹配的规则名
  db_scan_result.db_scan_results.[N].match_info.[N].rule_id
    string    匹配的规则ID
  db_scan_result.db_scan_results.[N].match_info.[N].rule_risk_level
    integer    匹配规则风险等级
  db_scan_result.db_scan_results.[N].match_info.[N].column_line.[N]
    array<integer>    风险数据行
  obs_scan_result.total
    integer    扫描结果总数
  obs_scan_result.db_scan_results.[N].task_id
    string    任务ID
  obs_scan_result.db_scan_results.[N].bucket_id
    string    OBS桶ID
  obs_scan_result.db_scan_results.[N].bucket_name
    string    OBS桶名称
  obs_scan_result.db_scan_results.[N].file_path
    string    文件路径
  obs_scan_result.db_scan_results.[N].file_name
    string    文件名
  obs_scan_result.db_scan_results.[N].md5
    string    文件md5值
  obs_scan_result.db_scan_results.[N].risk_level
    integer    风险等级
  obs_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    风险数据类型
  es_scan_result.total
    integer    扫描结果总数
  es_scan_result.db_scan_results.[N].task_id
    string    任务ID
  es_scan_result.db_scan_results.[N].index_name
    string    索引名
  es_scan_result.db_scan_results.[N].type_id
    string    类型ID
  es_scan_result.db_scan_results.[N].type_name
    string    类型名
  es_scan_result.db_scan_results.[N].risk_level
    integer    风险等级
  es_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    敏感数据类型
  es_scan_result.db_scan_results.[N].match_info.[N].field_name
    string    数据字段名
  es_scan_result.db_scan_results.[N].match_info.[N].rule_name
    string    规则名
  es_scan_result.db_scan_results.[N].match_info.[N].rule_id
    string    规则ID
  es_scan_result.db_scan_results.[N].match_info.[N].rule_risk_level
    integer    规则风险等级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_scan_result": {
    "db_scan_results": [
      {
        "db_name": "xxxxxx",
        "match_info": [
          {
            "column_line": [
              1,
              3
            ],
            "column_name": "phone",
            "rule_id": "xxxxxx",
            "rule_name": "xxxxxx",
            "rule_risk_level": 6
          },
          {
            "column_line": [
              1,
              3
            ],
            "column_name": "email",
            "rule_id": "xxxxxx",
            "rule_name": "xxxxxx",
            "rule_risk_level": 1
          }
        ],
        "risk_level": 6,
        "sensitive_data_type": [
          "xxxxxx",
          "xxxxxx"
        ],
        "table_id": "xxxxxx",
        "table_name": "student",
        "task_id": "xxxxxx"
      }
    ],
    "total": 1
  },
  "es_scan_result": null,
  "job_id": "xxxxxx",
  "job_name": "xxxxxx",
  "obs_scan_result": null,
  "type": "DATABASE"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
