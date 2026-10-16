# ShowDataFilteringResult

获取数据过滤校验结果

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/job/{{job_id}}/data-filtering/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --query_id
    required    string    query    数据过滤校验请求ID
```

## 请求示例

```bash
hcloud DRS ShowDataFilteringResult/v5 --cli-profile=profileName --project_id=value --job_id=value --query_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_count
    integer    数据过滤规则校验成功的数量
  failed_count
    integer    数据过滤规则校验失败的数量
  db_object_filtering_result.[N].db_name
    string    数据库库名。
  db_object_filtering_result.[N].schema_name
    string    数据库Schema名称。
  db_object_filtering_result.[N].table_name
    string    数据库表名称。
  db_object_filtering_result.[N].is_success
    boolean    数据过滤校验结果。
  db_object_filtering_result.[N].message
    string    当数据过滤校验结果是false，返回校验失败的原因。
  db_object_filtering_result.[N].source
    string    对比的来源
    - job 表示数据同步时的过滤
    - compare 表示数据对比的过滤
  db_object_filtering_result.[N].target_result
    string    校验目标库比对条件过滤的结果
  db_object_filtering_result.[N].source_result
    string    校验源库比对条件过滤的结果
  db_object_filtering_result.[N].target_message
    string    校验目标库比对条件过滤的失败原因
  db_object_filtering_result.[N].source_message
    string    校验源库比对条件过滤的失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_object_infos": [
    {
      "db_name": "testDb",
      "is_success": true,
      "message": null,
      "schema_name": "testSchema",
      "table_name": "testTable"
    },
    {
      "db_name": "testDb",
      "is_success": false,
      "message": "DATA_TRANSFORMATION_ALREADY_EXISTED",
      "schema_name": "testSchema",
      "table_name": "testTable"
    }
  ],
  "failed_count": 1,
  "is_force_refresh": false,
  "success_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
