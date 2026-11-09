# ShowSlowLogStatisticsNew

获取慢日志统计信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_time
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --statistics_field
    required    string    body    统计字段，取值范围：nodeId、sqlType、dbName、collection、user、client
  --node_ids.[N]
    optional    array<string>    body    节点ID列表
  --sort_asc
    optional    boolean    body    排序顺序（true：正序，false：逆序）
  --sort_field
    optional    string    body    排序字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ShowSlowLogStatisticsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSlowLogStatisticsNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1641081599000,
    "node_ids": [
      {}
    ],
    "sort_asc": true,
    "sort_field": "start_time",
    "start_time": 1640995200000,
    "statistics_field": "user"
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
hcloud DAS ShowSlowLogStatisticsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics_list.[N].execute_count
    integer    执行次数
  statistics_list.[N].avg_execute_time
    number    平均执行耗时(s)
  statistics_list.[N].max_execute_time
    number    最大执行耗时(s)
  statistics_list.[N].avg_lock_wait_time
    number    平均锁等待时间(s)
  statistics_list.[N].max_lock_wait_time
    number    最大锁等待时间(s)
  statistics_list.[N].avg_rows_examined
    number    平均扫描行数
  statistics_list.[N].max_rows_examined
    number    最大扫描行数
  statistics_list.[N].avg_rows_sent
    number    平均返回行数
  statistics_list.[N].max_rows_sent
    number    最大返回行数
  statistics_list.[N].avg_key_examined
    number    平均扫描索引数
  statistics_list.[N].max_key_examined
    number    最大扫描索引数
  statistics_list.[N].node_id
    string    节点ID，按nodeId统计时赋值
  statistics_list.[N].node_name
    string    节点名称，按nodeId统计时赋值
  statistics_list.[N].sql_type
    string    语句类型，按sqlType统计时赋值
  statistics_list.[N].db_name
    string    库名，按dbName、collection统计时赋值
  statistics_list.[N].collection
    string    数据库表，按collection统计时赋值
  statistics_list.[N].user
    string    用户名，按user统计时赋值
  statistics_list.[N].client
    string    客户端，按client统计时赋值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics_list": [
    {
      "avg_execute_time": 0,
      "avg_key_examined": 0,
      "avg_lock_wait_time": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 0,
      "client": "string",
      "collection": "string",
      "db_name": "string",
      "execute_count": 0,
      "max_execute_time": 0,
      "max_key_examined": 0,
      "max_lock_wait_time": 0,
      "max_rows_examined": 0,
      "max_rows_sent": 0,
      "node_id": "string",
      "node_name": "string",
      "sql_type": "string",
      "user": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
