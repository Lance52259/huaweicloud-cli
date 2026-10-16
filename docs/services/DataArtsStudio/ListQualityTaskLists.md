# ListQualityTaskLists

批量查询数据质量作业，返回质量作业列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/quality/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category_id
    optional    integer    query    category id
  --end_time
    optional    string    query    结束时间(搜索)
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    分页查询偏移量
  --order
    optional    string    query    排序方式
  --page_size
    optional    integer    query    page size
  --result_status
    optional    integer    query    最近运行结果 0：运行中 1：异常 2：告警 3：正常
  --rule_name
    optional    string    query    rule name
  --schedule_period
    optional    integer    query    schedule period
  --schedule_status
    optional    integer    query    schedule status
  --sort
    optional    string    query    排序字段
  --start
    optional    integer    query    start number
  --start_time
    optional    string    query    开始时间(搜索)
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListQualityTaskLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListQualityTaskLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "page_size": 1,
    "result_status": 1,
    "rule_name": "value",
    "schedule_period": 1,
    "schedule_status": 1,
    "sort": "value",
    "start": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListQualityTaskLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码，如DQC.0000，请求处理成功
  error_msg
    string    错误信息
  data
    object    返回的数据信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "num": 100,
      "page_search_result": [
        {
          "calc_offset_time": "2022-11-17T10:51:59+08:00",
          "create_offset_time": "2022-11-17T10:23:12+08:00",
          "creator": "test-user",
          "db_name": "",
          "dw_name": "",
          "id": "1042745498940891137",
          "modify_offset_time": "2022-11-17T10:23:46+08:00",
          "name": "rule-name",
          "schedule_status": 1
        }
      ]
    }
  ],
  "error_code": "DLG.2722",
  "error_msg": "DQC页面查询成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
