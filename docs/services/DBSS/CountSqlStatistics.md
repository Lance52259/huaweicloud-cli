# CountSqlStatistics

获取指定时间段内的SQL分布统计

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/statistics/trend/sql-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --regenerate
    required    integer    body    是否重新生成 
    - 1：是 
    - 0：否
  --db_id
    optional    string    body    数据库ID
  --time.end_time
    optional    string    body    结束时间
  --time.start_time
    optional    string    body    开始时间
  --time.time_range
    optional    string    body    时间范围
    - HALF_HOUR：半小时
    - HOUR：1小时
    - THREE_HOUR：3小时
    - TWELVE_HOUR：12小时
    - DAY：1天
    - WEEK：1周
    - MONTH：1个月
```

## 请求示例

1. 执行 `hcloud DBSS CountSqlStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS CountSqlStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_id": "value",
    "regenerate": 1,
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS CountSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  generate_time
    string    生成时间
  sql_statistics.[N].delete_num
    integer    删除数量
  sql_statistics.[N].insert_num
    integer    插入数量
  sql_statistics.[N].other_num
    integer    其他数量
  sql_statistics.[N].period
    string    周期
  sql_statistics.[N].select_num
    integer    查询数量
  sql_statistics.[N].update_num
    integer    更新数量
  status
    string    状态 
    - FINISHED：已完成 
    - RUNNING：运行中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "generate_time": "2025-08-20 07:58:58",
  "sql_statistics": [
    {
      "delete_num": 0,
      "insert_num": 0,
      "other_num": 0,
      "period": "2025-08-19 17:03:52",
      "select_num": 0,
      "update_num": 0
    },
    {
      "delete_num": 0,
      "insert_num": 0,
      "other_num": 0,
      "period": "2025-08-19 18:07:44",
      "select_num": 0,
      "update_num": 0
    }
  ],
  "status": "finished"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
