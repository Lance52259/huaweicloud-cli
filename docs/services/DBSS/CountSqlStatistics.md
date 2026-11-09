# CountSqlStatistics

获取指定时间段内的SQL分布统计

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/statistics/trend/sql-type`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS CountSqlStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS CountSqlStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_id": "S9M_WZgB9zc2zyuRqm-M",
    "regenerate": 1,
    "time": {
      "end_time": "2025-08-08 01:17:49",
      "start_time": "2025-08-08 01:17:49",
      "time_range": "WEEK"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS CountSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
