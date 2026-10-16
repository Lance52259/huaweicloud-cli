# ShowSlowLogDetail

获取StarRocks实例内核慢日志信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/slow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    string    body    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --limit
    required    integer    body    查询记录数。
  --node_id
    required    string    body    节点ID。
  --start_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --database
    optional    string    body    所属数据库。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数,后续分页查询时需要使用,可从上次查询的返回信息中获取。
  --operate_type
    optional    string    body    SQL语句类型，取空值，表示查询所有语句类型，也可指定如下日志类型：
    - INSERT
    - UPDATE
    - SELECT
    - DELETE
    - ALTER
    - DROP
    - CREATE
```

## 请求示例

1. 执行 `hcloud GaussDB ShowSlowLogDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowSlowLogDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": "value",
    "end_time": "value",
    "limit": 1,
    "line_num": "value",
    "node_id": "value",
    "operate_type": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowSlowLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_log_list.[N].node_id
    string    **参数解释**：
    
    节点ID。
    
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
  slow_log_list.[N].count
    string    **参数解释**：
    
    执行次数。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].time
    string    **参数解释**：
    
    执行时间。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].lock_time
    string    **参数解释**：
    
    等待锁时间。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].rows_sent
    string    **参数解释**：
    
    结果行数量。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].rows_examined
    string    **参数解释**：
    
    扫描的行数量。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].database
    string    **参数解释**： 
    
    所属数据库。
    
    
    **取值范围**： 
    
    gaussdb-mysql。
  slow_log_list.[N].users
    string    **参数解释**：
    
    账号名称。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].query_sample
    string    **参数解释**：
    
    执行语法。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].type
    string    **参数解释**：
    
    语句类型。
    
    
    **取值范围**： 
    - INSERT
    - UPDATE
    - SELECT
    - DELETE
    - ALTER
    - DROP
    - CREATE。
  slow_log_list.[N].start_time
    string    **参数解释**：
    
    发生时间，UTC时间。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].client_ip
    string    **参数解释**：
    
    IP地址。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].line_num
    string    **参数解释**：
    
    日志单行序列号。
    
    
    **取值范围**： 
    
    不涉及。
  slow_log_list.[N].slow_log_date
    integer    **参数解释**：
    
    慢日志日期。
    
    
    **取值范围**： 
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_log_list": [
    {
      "client_ip": "192.*.*.1",
      "count": 1,
      "database": "gaussdb-mysql",
      "line_num": 1669344916000,
      "lock_time": "0.00003 s",
      "node_id": "cc07c60e94ec4575989840e648fb4f66no07",
      "query_sample": "INSERT INTO time_zone_name (Name, Time_zone_id) VALUES (N @time_zone_id);",
      "rows_examined": 0,
      "rows_sent": 0,
      "start_time": "2022-11-25T10:55:16.000",
      "time": "1.04899 s",
      "type": "INSERT",
      "users": "root"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
