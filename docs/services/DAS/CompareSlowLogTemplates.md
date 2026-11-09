# CompareSlowLogTemplates

对比慢日志模板列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/contrast-slow-log-tpl-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --base_line_end_time
    optional    integer    body    基线日期结束时间（Unix timestamp），单位：毫秒
  --base_line_start_time
    optional    integer    body    基线日期开始时间（Unix timestamp），单位：毫秒
  --comparative_end_time
    optional    integer    body    对比日期结束时间（Unix timestamp），单位：毫秒
  --comparative_start_time
    optional    integer    body    对比日期开始时间（Unix timestamp），单位：毫秒
  --cur_page
    optional    integer    body    页码
  --per_page
    optional    integer    body    每页记录数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS CompareSlowLogTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CompareSlowLogTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "base_line_end_time": 1640995199000,
    "base_line_start_time": 1640908800000,
    "comparative_end_time": 1641081599000,
    "comparative_start_time": 1640995200000,
    "cur_page": 1,
    "per_page": 10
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
hcloud DAS CompareSlowLogTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  contrasts.[N].template_of_pre_day.[N].sql_template
    string    SQL模板。
  contrasts.[N].template_of_pre_day.[N].sql_template_id
    string    SQL模板ID。
  contrasts.[N].template_of_pre_day.[N].sql_sample
    string    SQL样本。
  contrasts.[N].template_of_pre_day.[N].sql_sample_user
    string    SQL样本执行用户。
  contrasts.[N].template_of_pre_day.[N].db_names.[N]
    array<string>    库名。
  contrasts.[N].template_of_pre_day.[N].execute_count
    integer    执行次数。
  contrasts.[N].template_of_pre_day.[N].avg_execute_time
    number    平均执行耗时(ms)。
  contrasts.[N].template_of_pre_day.[N].max_execute_time
    number    最大执行耗时(ms)。
  contrasts.[N].template_of_pre_day.[N].avg_lock_wait_time
    number    平均锁等待时间(ms)。
  contrasts.[N].template_of_pre_day.[N].max_lock_wait_time
    number    最大锁等待时间(ms)。
  contrasts.[N].template_of_pre_day.[N].avg_rows_examined
    number    平均扫描行数。
  contrasts.[N].template_of_pre_day.[N].max_rows_examined
    number    最大扫描行数。
  contrasts.[N].template_of_pre_day.[N].avg_rows_sent
    number    平均返回行数。
  contrasts.[N].template_of_pre_day.[N].max_rows_sent
    number    最大返回行数。
  contrasts.[N].template_of_cur_day.[N].sql_template
    string    SQL模板。
  contrasts.[N].template_of_cur_day.[N].sql_template_id
    string    SQL模板ID。
  contrasts.[N].template_of_cur_day.[N].sql_sample
    string    SQL样本。
  contrasts.[N].template_of_cur_day.[N].sql_sample_user
    string    SQL样本执行用户。
  contrasts.[N].template_of_cur_day.[N].db_names.[N]
    array<string>    库名。
  contrasts.[N].template_of_cur_day.[N].execute_count
    integer    执行次数。
  contrasts.[N].template_of_cur_day.[N].avg_execute_time
    number    平均执行耗时(ms)。
  contrasts.[N].template_of_cur_day.[N].max_execute_time
    number    最大执行耗时(ms)。
  contrasts.[N].template_of_cur_day.[N].avg_lock_wait_time
    number    平均锁等待时间(ms)。
  contrasts.[N].template_of_cur_day.[N].max_lock_wait_time
    number    最大锁等待时间(ms)。
  contrasts.[N].template_of_cur_day.[N].avg_rows_examined
    number    平均扫描行数。
  contrasts.[N].template_of_cur_day.[N].max_rows_examined
    number    最大扫描行数。
  contrasts.[N].template_of_cur_day.[N].avg_rows_sent
    number    平均返回行数。
  contrasts.[N].template_of_cur_day.[N].max_rows_sent
    number    最大返回行数。
  contrasts.[N].execute_time_increase
    boolean    执行耗时是否增长
  contrasts.[N].lock_wait_increase
    boolean    锁等待耗时是否增长
  contrasts.[N].new_template
    boolean    是否新增模板
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "contrasts": [
    {
      "execute_time_increase": true,
      "lock_wait_increase": true,
      "new_template": true,
      "template_of_cur_day": [
        {
          "avg_execute_time": 0,
          "avg_lock_wait_time": 0,
          "avg_rows_examined": 0,
          "avg_rows_sent": 0,
          "db_names": [
            "string"
          ],
          "execute_count": 0,
          "max_execute_time": 0,
          "max_lock_wait_time": 0,
          "max_rows_examined": 0,
          "max_rows_sent": 0,
          "sql_sample": "string",
          "sql_sample_user": "string",
          "sql_template": "string",
          "sql_template_id": "string"
        }
      ],
      "template_of_pre_day": [
        {
          "avg_execute_time": 0,
          "avg_lock_wait_time": 0,
          "avg_rows_examined": 0,
          "avg_rows_sent": 0,
          "db_names": [
            "string"
          ],
          "execute_count": 0,
          "max_execute_time": 0,
          "max_lock_wait_time": 0,
          "max_rows_examined": 0,
          "max_rows_sent": 0,
          "sql_sample": "string",
          "sql_sample_user": "string",
          "sql_template": "string",
          "sql_template_id": "string"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
