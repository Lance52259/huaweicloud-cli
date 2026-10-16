# ListOnlineDdlTaskRecords

查询无锁变更任务记录列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/operation-records`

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
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    optional    string    query    **参数解释**：
    
    查询的结束时间戳，格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区，
    传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由数字组成，长度为13个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：            
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    10。
  --offset
    optional    integer    query    **参数解释**：            
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0。
    
    **默认取值**：
    
    0。
  --start_time
    optional    string    query    **参数解释**：
    
    查询的起始时间戳，格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区，
    传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由数字组成，长度为13个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ListOnlineDdlTaskRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].task_id
    string    **参数解释**：
    
    无锁变更任务记录标识。
    
    **取值范围**：
    
    不涉及。
  records.[N].task_content.[N].schema
    string    **参数解释**：
    
    无锁变更的目标数据库。
    
    **取值范围**：
    不涉及。
  records.[N].task_content.[N].ddl_info.[N].table
    string    **参数解释**：
    
     无锁变更的目标表。
    
    **取值范围**：
     不涉及。
  records.[N].task_content.[N].ddl_info.[N].sql
    string    **参数解释**：
    
    无锁变更的具体执行SQL。
    
    **取值范围**：
      不涉及。
  records.[N].created_at
    integer    **参数解释**：
    
    无锁变更任务创建时间，13位毫秒时间戳。
    
    **取值范围**：
    不涉及。
  records.[N].ended_at
    integer    **参数解释**：
    
    无锁变更任务结束时间，13位毫秒时间戳。
    
    **取值范围**：
    不涉及。
  records.[N].task_status
    string    **参数解释**：
    
    无锁变更任务执行状态。
    
    **取值范围**：
      - checking：表示正在执行预检查步骤。
      - check successful： 表示预检查步骤执行成功。
      - check failed： 表示预检查步骤执行失败。
      - altering： 表示正在任务正在执行变更步骤。
      - alter successful： 表示变更步骤执行成功。
      - alter failed： 表示变更步骤执行失败。
      - stopping：表示正在执行停止任务步骤。
      - stop successful： 表示执行停止步骤成功。
      - stop failed： 表示执行停止步骤失败。
      - cleaning： 表示正在执行清理临时表步骤。
      - clean successful： 表示清理临时表步骤执行成功。
      - clean failed： 表示清理临时表步骤执行失败。
  records.[N].alter_stage
    integer    **参数解释**：
    
    表示数据库内核层面无锁变更任务运行阶段。
    
    **取值范围**：
    
     - 0：表示无锁变更任务未开始。
     - 1：表示无锁变更任务已完成资源初始化。
     - 2：表示无锁变更任务正在运行。
     - 3：表示无锁变更任务已完成。
  records.[N].percentage
    number    **参数解释**：
    
    无锁变更任务百分比进度，1位小数精度。
    
    **取值范围**：
    
    0.0-100.0。
  records.[N].error_reason
    string    **参数解释**：
    
    无锁变更任务失败原因，任务执行失败时有返回值。
    
    **取值范围**：
    不涉及。
  records.[N].temp_table_name
    string    **参数解释**：
    
    无锁变更任务临时表名称，关闭临时表自动清理时有返回值。
    
    **取值范围**：
    不涉及。
  total_count
    integer    **参数解释**：
      无锁变更任务记录总数，整数。
    
    **取值范围**：
      ≥0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "alter_stage": 3,
      "created_at": 1743563656172,
      "ended_at": 1743563683552,
      "error_reason": "XXX",
      "percentage": 100,
      "task_content": [
        {
          "ddl_info": [
            {
              "sql": "Alter table test_tb add name varchar(11)",
              "table": "test_tb"
            }
          ],
          "schema": "testdb"
        }
      ],
      "task_id": "42371a73-a6ec-43e4-89d6-540f492f7e7b",
      "task_status": "alter successful",
      "temp_table_name": "~test_tb_20250402111436_del"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
