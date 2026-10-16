# ShowHealthObjectCompareJobOverview

获取健康对比对象级对比概览。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs/object/{{compare_job_id}}`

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
```

## 请求示例

```bash
hcloud DRS ShowHealthObjectCompareJobOverview/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  compare_result.[N].type
    string    对象类型。取值：
    - DB：数据库。
    - TABLE：表。
    - VIEW：视图。
    - EVENT：事件。
    - ROUTINE：存储过程和函数。
    - INDEX：索引。
    - TRIGGER：触发器。
    - SYNONYM：同义词。
    - FUNCTION：函数。
    - PROCEDURE：存储过程。
    - TYPE：自定义类型。
    - RULE：规则。
    - DEFAULT_TYPE：缺省值。
    - PLAN_GUIDE：执行计划。
    - CONSTRAINT：约束。
    - FILE_GROUP：文件组。
    - PARTITION_FUNCTION：分区函数。
    - PARTITION_SCHEME：分区方案。
    - TABLE_COLLATION：表的排序规则。
    - EXTENSIONS：插件。
  compare_result.[N].source_count
    integer    源数量。
  compare_result.[N].target_count
    integer    目标数量。
  compare_result.[N].status
    integer    对比结果：
    - 0：不一致。
    - 2：一致。
    - 3：未完成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_result": [
    {
      "source_count": 1,
      "status": 2,
      "target_count": 1,
      "type": "DB"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "INDEX"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE_COLLATION"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
