# BatchShowParams

在进行数据库迁移时，为了确保迁移成功后业务应用的使用不受影响，数据复制服务提供了参数对比功能帮助您进行源库和目标库参数一致性对比，此接口可以获取源库和目标库的数据库参数。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-get-params`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N]
    required    array<string>    body    查询任务ID集合。
  --refresh
    required    string    body    是否重新获取数据库参数，1代表是，0代表否（从缓存中获取），第一次调用时请设置为1。
```

## 请求示例

1. 执行 `hcloud DRS BatchShowParams/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchShowParams/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "refresh": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchShowParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  params_list.[N].params.[N].compare_result
    string    参数对比结果
  params_list.[N].params.[N].data_type
    string    参数类型
    figure，string
  params_list.[N].params.[N].group
    string    分组。
    - common-常规参数
    - performance-性能参数
  params_list.[N].params.[N].key
    string    参数名
    binlog_cache_size，binlog_stmt_cache_size，bulk_insert_buffer_size，character_set_server，collation_server...
  params_list.[N].params.[N].need_restart
    string    是否需要重启
  params_list.[N].params.[N].source_value
    string    源数据库参数值
  params_list.[N].params.[N].target_value
    string    目标数据库参数值
  params_list.[N].params.[N].value_range
    string    参数范围
  params_list.[N].params.[N].error_code
    string    错误码
  params_list.[N].params.[N].error_message
    string    错误信息
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "count": 1,
  "params_list": [
    {
      "params": [
        {
          "compare_result": "false",
          "data_type": "figure",
          "group": "performance",
          "key": "binlog_cache_size",
          "need_restart": "false",
          "source_value": "16384",
          "target_value": "32768",
          "value_range": "4096-16777216"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "binlog_stmt_cache_size",
          "need_restart": "false",
          "source_value": "32768",
          "target_value": "32768",
          "value_range": "4096-16777216"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "bulk_insert_buffer_size",
          "need_restart": "false",
          "source_value": "8388608",
          "target_value": "8388608",
          "value_range": "0-18446744073709551615"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "character_set_server",
          "need_restart": "true",
          "source_value": "utf8",
          "target_value": "utf8",
          "value_range": "utf8|latin1|gbk|utf8mb4"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "collation_server",
          "need_restart": "true",
          "source_value": "utf8_general_ci",
          "target_value": "utf8_general_ci",
          "value_range": "latin1_german1_ci|latin1_swedish_ci|latin1_danish_ci|latin1_german2_ci|latin1_bin|latin1_general_ci|latin1_general_cs|latin1_spanish_ci|gbk_chinese_ci|gbk_bin|utf8_general_ci|utf8_bin|utf8_unicode_ci|utf8_icelandic_ci|utf8_latvian_ci|utf8_romanian_ci|utf8_slovenian_ci|utf8_polish_ci|utf8_estonian_ci|utf8_spanish_ci|utf8_swedish_ci|utf8_turkish_ci|utf8_czech_ci|utf8_danish_ci|utf8_lithuanian_ci|utf8_slovak_ci|utf8_spanish2_ci|utf8_roman_ci|utf8_persian_ci|utf8_esperanto_ci|utf8_hungarian_ci|utf8_sinhala_ci|utf8mb4_general_ci|utf8mb4_bin|utf8mb4_unicode_ci|utf8mb4_icelandic_ci|utf8mb4_latvian_ci|utf8mb4_romanian_ci|utf8mb4_slovenian_ci|utf8mb4_polish_ci|utf8mb4_estonian_ci|utf8mb4_spanish_ci|utf8mb4_swedish_ci|utf8mb4_turkish_ci|utf8mb4_czech_ci|utf8mb4_danish_ci|utf8mb4_lithuanian_ci|utf8mb4_slovak_ci|utf8mb4_spanish2_ci|utf8mb4_roman_ci|utf8mb4_persian_ci|utf8mb4_esperanto_ci|utf8mb4_hungarian_ci|utf8mb4_sinhala_ci"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "connect_timeout",
          "need_restart": "false",
          "source_value": "10",
          "target_value": "10",
          "value_range": "2-31536000"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "explicit_defaults_for_timestamp",
          "need_restart": "true",
          "source_value": "OFF",
          "target_value": "OFF",
          "value_range": "ON|OFF"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "innodb_buffer_pool_size",
          "need_restart": "true",
          "source_value": "536870912",
          "target_value": "536870912",
          "value_range": "5242880-2147483648"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "innodb_flush_log_at_trx_commit",
          "need_restart": "false",
          "source_value": "1",
          "target_value": "1",
          "value_range": "0|1|2"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "innodb_lock_wait_timeout",
          "need_restart": "false",
          "source_value": "50",
          "target_value": "50",
          "value_range": "1-1073741824"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "key_buffer_size",
          "need_restart": "false",
          "source_value": "16777216",
          "target_value": "16777216",
          "value_range": "8-9223372036854771712"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "long_query_time",
          "need_restart": "false",
          "source_value": "1.000000",
          "target_value": "1.000000",
          "value_range": "0.03-3600"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "max_connections",
          "need_restart": "false",
          "source_value": "800",
          "target_value": "800",
          "value_range": "1-100000"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "net_read_timeout",
          "need_restart": "false",
          "source_value": "30",
          "target_value": "30",
          "value_range": "1-31536000"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "net_write_timeout",
          "need_restart": "false",
          "source_value": "60",
          "target_value": "60",
          "value_range": "1-31536000"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "read_buffer_size",
          "need_restart": "false",
          "source_value": "262144",
          "target_value": "262144",
          "value_range": "8192-2147479552"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "read_rnd_buffer_size",
          "need_restart": "false",
          "source_value": "524288",
          "target_value": "524288",
          "value_range": "1-2147483647"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "sort_buffer_size",
          "need_restart": "false",
          "source_value": "262144",
          "target_value": "262144",
          "value_range": "32768-18446744073709551615"
        },
        {
          "compare_result": "true",
          "data_type": "figure",
          "group": "performance",
          "key": "sync_binlog",
          "need_restart": "false",
          "source_value": "1",
          "target_value": "1",
          "value_range": "0-4294967295"
        },
        {
          "compare_result": "true",
          "data_type": null,
          "group": "common",
          "key": "tx_isolation",
          "need_restart": "false",
          "source_value": "REPEATABLE-READ",
          "target_value": "REPEATABLE-READ",
          "value_range": "READ-UNCOMMITTED|READ-COMMITTED|REPEATABLE-READ|SERIALIZABLE"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
