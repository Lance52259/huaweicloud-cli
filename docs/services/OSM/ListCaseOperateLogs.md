# ListCaseOperateLogs

查询工单操作日志

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases/{{case_id}}/operate-logs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --case_id
    required    string    path    工单id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

1. 执行 `hcloud OSM ListCaseOperateLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListCaseOperateLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "case_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud OSM ListCaseOperateLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  incident_operate_log_list.[N].incident_log_id
    string    工单日志id
  incident_operate_log_list.[N].incident_id
    string    工单id
  incident_operate_log_list.[N].operate_type
    integer    操作类型
  incident_operate_log_list.[N].operator_type
    integer    操作员类型
  incident_operate_log_list.[N].operator_id
    string    操作员id
  incident_operate_log_list.[N].operator_name
    string    操作员名称
  incident_operate_log_list.[N].operate_desc
    string    操作描述
  incident_operate_log_list.[N].operate_time
    string    操作时间
  incident_operate_log_list.[N].timestamp_operate_time
    string    工单操作时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incident_operate_log_list": [
    {
      "incident_id": "string",
      "incident_log_id": "string",
      "operate_desc": "string",
      "operate_time": "string",
      "operate_type": 0,
      "operator_id": "string",
      "operator_name": "string",
      "operator_type": 0,
      "timestamp_operate_time": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
