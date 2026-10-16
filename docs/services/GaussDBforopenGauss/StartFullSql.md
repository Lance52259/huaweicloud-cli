# StartFullSql

开启全量SQL功能。使实例Agent侧开启内核侧全量SQL能力，持续化采集GaussDB数据库实例上的执行SQL语句，定时批量持久化存储于LTS云服务对应日志流中。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/full-sqls/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为32个字符。
    **默认取值**:
    不涉及。
  --lts_config.log_group_name
    required    string    body    **参数解释**:
    LTS日志组名称。
    **约束限制**:
    满足正则匹配表达式校验：^GROUP_GAUSSDB_APS-[a-zA-Z0-9-_]{32}in(14|20)$。
    **取值范围**:
    通常为GROUP_GAUSSDB_APS-实例ID。
    **默认取值**:
    不涉及。
  --lts_config.log_stream_name
    required    string    body    **参数解释**:
    LTS日志流名称。
    **约束限制**:
    满足正则匹配表达式校验：^GROUP_GAUSSDB_APS-[a-zA-Z0-9-_]{32}in(14|20)$。
    **取值范围**:
    通常为STREAM_APS_FULL_SQL-实例ID。
    **默认取值**:
    不涉及。
  --save_days
    required    integer    body    **参数解释**:
    全量SQL采集数据最大保留天数。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 30]
    **默认取值**:
    不涉及。
  --storage_mode
    required    string    body    **参数解释**:
    存储类型。
    **约束限制**:
    公有云场景，只支持LTS云日志服务存储。
    **取值范围**:
    - LTS：LTS云日志服务。
    
    **默认取值**:
    不涉及。
  --is_exclude_sys_user
    optional    boolean    body    **参数解释**:
    是否过滤系统用户。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：过滤系统用户。
    - false：不过滤系统用户。
    
    **默认取值**:
    不涉及。
  --sql_type_range.[N].category
    optional    string    body    **参数解释**:
    SQL类型的归类名称。
    **约束限制**:
    - 对常用SQL类型，简单归类为6个类别，每个类别对应一组固定的采集SQL语句类型列表，采用前缀进行匹配。
    - 对于其他场景，可以使用自定义类别，允许按需自定义采集SQL的语句前缀。
    
    **取值范围**:
    - all：不区分SQL类型，全部采集。
    - ddl：只采集DDL语句类别，包含如下SQL语句类型：
    create, alter, drop, truncate, reindex, vacuum, analyze, declare, move, close。
    - dml：只采集DML语句类型，包含如下SQL语句类型：
    insert, update, delete, merge, show, explain, prepare, lock, copy, execute, deallocate。
    - dcl：只采集DCL语句类型，包含如下SQL语句类型：
    grant, revoke, reassign, set。
    - tcl：只采集TCL语句类型，包含如下SQL语句类型：
    begin, commit, rollback, start, savepoint, checkpoint, release savepoint。
    - dql：只采集DQL语句类型，包含如下SQL语句类型：
    select。
    - custom：采集自定义语句类型。需在prefixes字段中，填写要采集的SQL语句前缀片段。
    
    **默认取值**:
    不涉及。
  --sql_type_range.[N].prefixes.[N]
    optional    array<string>    body    **参数解释**:
    针对custom自定义类别，指定要采集的SQL语句类型的列表，默认取值为[]。采集过程中，采用前缀方式对SQL文本进行匹配。
    **约束限制**:
    - category取值custom时，此参数必填，不可为空。
    - category取值其他类别时，此参数忽略。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss StartFullSql --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss StartFullSql --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_exclude_sys_user": true,
    "lts_config": {
      "log_group_name": "value",
      "log_stream_name": "value"
    },
    "save_days": 1,
    "sql_type_range": [
      {
        "category": "value",
        "prefixes": [
          {}
        ]
      }
    ],
    "storage_mode": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss StartFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    任务ID。
    **约束限制**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "d3eef567-4be6-424c-860f-75684457bf72"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
