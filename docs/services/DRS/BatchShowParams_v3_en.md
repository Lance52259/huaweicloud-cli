# BatchShowParams

To ensure that service applications are not affected after the migration, DRS provides parameter comparison to help you compare parameters between the source and destination databases. This API is used to obtain database parameters of the source and destination databases.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-get-params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Querying the task ID set.
  --refresh
    required    string    body    Whether to obtain database parameters again. 1 indicates yes, and 0 indicates no (obtaining parameters from the cache). Set this parameter to 1 when this API is called for the first time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchShowParams/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchShowParams/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "refresh": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchShowParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  params_list.[N].params.[N].compare_result
    string    Parameter comparison results.
  params_list.[N].params.[N].data_type
    string    Parameter type.
    Values: **figure** and **string**
  params_list.[N].params.[N].group
    string    Group.
    - common: common parameter
    - performance: performance parameters
  params_list.[N].params.[N].key
    string    Parameter name.
    binlog_cache_size, binlog_stmt_cache_size, bulk_insert_buffer_size, character_set_server, collation_server...
  params_list.[N].params.[N].need_restart
    string    Whether to restart.
  params_list.[N].params.[N].source_value
    string    Source database parameter value.
  params_list.[N].params.[N].target_value
    string    Parameter value of the destination database.
  params_list.[N].params.[N].value_range
    string    Value range.
  params_list.[N].params.[N].error_code
    string    Error code.
  params_list.[N].params.[N].error_message
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 202)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
