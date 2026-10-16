# ListFullSqlSwitches

查询全量SQL开关记录列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-switches`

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
  --limit
    required    integer    query    **参数解释**:
    查询记录数。
    **约束限制**:
    不涉及。
    **取值范围**:
    1~1000。
    **默认取值**:
    默认为100。
  --offset
    required    integer    query    **参数解释**:
    索引位置，偏移量。
    **约束限制**:
    不涉及。
    **取值范围**:
    0 ~ 2,147,483,647。
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListFullSqlSwitches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListFullSqlSwitches --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListFullSqlSwitches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    总记录数量。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].is_open
    boolean    **参数解释**:
    是否开启全量SQL。
    **取值范围**:
    - true：已开启。
    - false：已关闭。
  full_sql_switches.[N].begin_time
    string    **参数解释**:
    开关状态持续的开始时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].end_time
    string    **参数解释**:
    开关状态持续的结束时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围**:
    为null则表示，开关状态还在持续，没有发生切换。
  full_sql_switches.[N].save_days
    integer    **参数解释**:
    已采集的全量SQL数据的最大保留天数。
    **取值范围**:
    [1,30]
  full_sql_switches.[N].storage_mode
    string    **参数解释**:
    全量SQL数据存储类型。
    **取值范围**:
    - LTS：LTS云日志服务。
  full_sql_switches.[N].lts_config.log_group_name
    string    **参数解释**:
    LTS日志组名称。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].lts_config.log_group_id
    string    **参数解释**:
    LTS日志组ID。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].lts_config.group_log_type
    string    **参数解释**:
    LTS日志组类别。
    **取值范围**:
    通常为asp_log，标识为智能运维专用日志组。
  full_sql_switches.[N].lts_config.group_ttl_in_days
    integer    **参数解释**:
    LTS日志组中数据最大保留天数。
    **取值范围**:
    [1,30]
  full_sql_switches.[N].lts_config.log_stream_name
    string    **参数解释**:
    LTS日志流名称。
    **取值范围**:
    通常为STREAM_APS_FULL_SQL-实例ID。
  full_sql_switches.[N].lts_config.log_stream_id
    string    **参数解释**:
    LTS日志流ID。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].lts_config.stream_log_type
    string    **参数解释**:
    LTS日志流类别。
    **取值范围**:
    通常为full_sql，标识为全量SQL专用日志流。
  full_sql_switches.[N].lts_config.stream_ttl_in_days
    integer    **参数解释**:
    LTS日志流中数据最大保留天数。
    **取值范围**:
    [1,30]
  full_sql_switches.[N].lts_config.stream_structure_config_id
    string    **参数解释**:
    LTS日志流结构化配置ID。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].lts_config.stream_index_config_id
    string    **参数解释**:
    LTS日志流索引配置ID。
    **取值范围**:
    不涉及。
  full_sql_switches.[N].sql_type_range.[N].category
    string    **参数解释**:
    SQL类型的归类名称。
    - 对常用SQL类型，简单归类为6个类别，每个类别对应一组固定的采集SQL语句类型列表，采用前缀进行匹配。
    - 对于其他场景，可以使用自定义类别，允许按需自定义采集SQL的语句前缀。
    
    **取值范围**:
    - all：不区分SQL类型，全部采集。
    - ddl：只采集DDL语句类型。
    - dml：只采集DML语句类型。
    - dcl：只采集DCL语句类型。
    - tcl：只采集TCL语句类型。
    - dql：只采集DQL语句类型。
    - custom：采集自定义语句类型。
  full_sql_switches.[N].sql_type_range.[N].prefixes.[N]
    array<string>    **参数解释**:
    对应SQL类别中，采集的SQL语句类型列表，采用前缀方式进行匹配。
    对应不同的SQL类别，取值有所不同，对应关系如下：
    - all：不区分SQL类型，全部采集。对应取值为：
    [".*"]。
    - ddl：只采集DDL语句类别，对于取值为：
    ["create", "alter", "drop", "truncate", "reindex", "vacuum", "analyze", "declare", "move", "close"]。
    - dml：只采集DML语句类型，对于取值为：
    ["insert", "update", "delete", "merge", "show", "explain", "prepare", "lock", "copy", "execute", "deallocate"]。
    - dcl：只采集DCL语句类型，对于取值为：
    ["grant", "revoke", "reassign", "set"]。
    - tcl：只采集TCL语句类型，对于取值为：
    ["begin", "commit", "rollback", "start", "savepoint", "checkpoint", "release savepoint"]。
    - dql：只采集DQL语句类型，对于取值为：
    ["select"]。
    - custom：采集自定义语句类型。对应取值为：
    开启全量SQL时，用户填写的自定义SQL语句类型列表。
    
    **取值范围**:
    不涉及。
  full_sql_switches.[N].sql_type_range.[N].is_preset
    boolean    **参数解释**:
    对应SQL类别是否为预置类别。
    **取值范围**:
    - true：对应category取值all、ddl 、dml 、dcl 、tcl 、dql 。
    - false：对应category取值custom。
  full_sql_switches.[N].is_exclude_sys_user
    boolean    **参数解释**:
    实例ID。
    **取值范围**:
    不涉及。是否过滤系统用户。使能该选项后，全量SQL采集将会跳过系统用户所执行的SQL记录
  allowed_sql_types.[N].category
    string    **参数解释**:
    SQL类型的归类名称。
    对常用SQL类型，简单归类为6个类别，每个类别对应一组固定的采集SQL语句类型列表，采用前缀进行匹配。
    对于其他场景，可以使用自定义类别，允许按需自定义采集SQL的语句前缀。
    **取值范围**:
    - all：不区分SQL类型，全部采集。
    - ddl：只采集DDL语句类型。
    - dml：只采集DML语句类型。
    - dcl：只采集DCL语句类型。
    - tcl：只采集TCL语句类型。
    - dql：只采集DQL语句类型。
    - custom：采集自定义语句类型。
  allowed_sql_types.[N].prefixes.[N]
    array<string>    **参数解释**:
    对应SQL类别中，采集的SQL语句类型列表，采用前缀方式进行匹配。
    **取值范围**:
    - all：不区分SQL类型，全部采集。对应取值为：[".*"]。
    - ddl：只采集DDL语句类别，对于取值为：["create", "alter", "drop", "truncate", "reindex", "vacuum", "analyze", "declare", "move", "close"]。
    - dml：只采集DML语句类型，对于取值为：["insert", "update", "delete", "merge", "show", "explain", "prepare", "lock", "copy", "execute", "deallocate"]。
    - dcl：只采集DCL语句类型，对于取值为：["grant", "revoke", "reassign", "set"]。
    - tcl：只采集TCL语句类型，对于取值为：["begin", "commit", "rollback", "start", "savepoint", "checkpoint", "release savepoint"]。
    - dql：只采集DQL语句类型，对于取值为：["select"]。
    - custom：采集自定义语句类型。对应取值为：开启全量SQL时，用户填写的自定义SQL语句类型列表。
  allowed_sql_types.[N].is_preset
    boolean    **参数解释**:
    对应SQL类别是否为预置类别。
    **取值范围**:
    - true：对应category取值all、ddl 、dml 、dcl 、tcl 、dql 。
    - false：对应category取值custom。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_sql_switches": [
    {
      "begin_time": "2022-05-09T16:01:10+0800",
      "end_time": "2022-05-08T16:01:10+0800",
      "is_exclude_sys_user": true,
      "is_open": true,
      "lts_config": [
        {
          "group_log_type": "aps_log",
          "group_ttl_in_days": 30,
          "log_group_id": "efef2094-2096-4544-97c3-c91573880cd9",
          "log_group_name": "GROUP_GAUSSDB_APS-9e4e46a450f348e3945872186622cbc2in14",
          "log_stream_id": "d8346087-b578-4c2d-9dd0-8a77f1c2c3ec",
          "log_stream_name": "STREAM_APS_FULL_SQL-9e4e46a450f348e3945872186622cbc2in14",
          "stream_index_config_id": "fc464367-6322-4461-bbad-6c535e597e4e",
          "stream_log_type": "full_sql",
          "stream_structure_config_id": "948b120ea75f49989c5e260b2dca037a_e1cfeba9-b947-4106-87f4-ea18857a036d_fc464367-6322-4461-bbad-6c535e597e4e",
          "stream_ttl_in_days": 30
        }
      ],
      "save_days": 7,
      "sql_type_range": [
        {
          "category": "dml",
          "is_preset": true,
          "prefixes": [
            "insert",
            "update",
            "delete",
            "merge"
          ]
        },
        {
          "category": "dql",
          "is_preset": true,
          "prefixes": [
            "select",
            "show"
          ]
        },
        {
          "category": "custom",
          "is_preset": false,
          "prefixes": [
            "explain"
          ]
        }
      ],
      "storage_mode": "LTS"
    },
    {
      "begin_time": "2022-05-05T16:01:10+0800",
      "end_time": "2022-05-04T16:01:10+0800",
      "is_exclude_sys_user": false,
      "is_open": false,
      "lts_config": null,
      "save_days": null,
      "sql_type_range": [],
      "storage_mode": null
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
