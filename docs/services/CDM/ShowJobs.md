# ShowJobs

查询作业接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --job_name
    required    string    path    查询多个作业用all,查询单个作业输入作业名
  --filter
    optional    string    query    当“job_name”为“all”时，此参数用于模糊过滤作业
  --jobType
    optional    string    query    作业类型:
    - jobType=NORMAL_JOB：表示查询表/文件迁移的作业。
    - jobType=BATCH_JOB：表示查询整库迁移的作业。
    - jobType=SCENARIO_JOB：表示查询场景迁移的作业。
    - 不指定该参数时，默认只查询表/文件迁移的作业。
  --page_no
    optional    integer    query    指定作业页号
  --page_size
    optional    integer    query    每页作业数，值在10-100之间
```

## 请求示例

1. 执行 `hcloud CDM ShowJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM ShowJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "jobType": "value",
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud CDM ShowJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    作业数,查询单个作业时为0
  jobs.[N].job_type
    string    作业类型：
    - NORMAL_JOB：表/文件迁移。
    - BATCH_JOB：整库迁移。
    - SCENARIO_JOB：场景迁移。
  jobs.[N].from-connector-name
    string    源端连接类型
  jobs.[N].to-config-values.configs.[N].inputs.[N].name
    string    参数名
  jobs.[N].to-config-values.configs.[N].inputs.[N].value
    object    参数值
  jobs.[N].to-config-values.configs.[N].inputs.[N].type
    string    值类型
  jobs.[N].to-config-values.configs.[N].name
    string    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  jobs.[N].to-config-values.configs.[N].id
    integer    配置ID
  jobs.[N].to-config-values.configs.[N].type
    string    配置类型
  jobs.[N].to-config-values.extended-configs.name
    string    扩展参数属性名称
  jobs.[N].to-config-values.extended-configs.value
    string    cdm-base64编码后的值
  jobs.[N].to-link-name
    string    目的端连接名称
  jobs.[N].driver-config-values.configs.[N].inputs.[N].name
    string    参数名
  jobs.[N].driver-config-values.configs.[N].inputs.[N].value
    object    参数值
  jobs.[N].driver-config-values.configs.[N].inputs.[N].type
    string    值类型
  jobs.[N].driver-config-values.configs.[N].name
    string    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  jobs.[N].driver-config-values.configs.[N].id
    integer    配置ID
  jobs.[N].driver-config-values.configs.[N].type
    string    配置类型
  jobs.[N].driver-config-values.extended-configs.name
    string    扩展参数属性名称
  jobs.[N].driver-config-values.extended-configs.value
    string    cdm-base64编码后的值
  jobs.[N].from-config-values.configs.[N].inputs.[N].name
    string    参数名
  jobs.[N].from-config-values.configs.[N].inputs.[N].value
    object    参数值
  jobs.[N].from-config-values.configs.[N].inputs.[N].type
    string    值类型
  jobs.[N].from-config-values.configs.[N].name
    string    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  jobs.[N].from-config-values.configs.[N].id
    integer    配置ID
  jobs.[N].from-config-values.configs.[N].type
    string    配置类型
  jobs.[N].from-config-values.extended-configs.name
    string    扩展参数属性名称
  jobs.[N].from-config-values.extended-configs.value
    string    cdm-base64编码后的值
  jobs.[N].to-connector-name
    string    目的端连接类型
  jobs.[N].name
    string    作业名称，长度在1到240个字符之间
  jobs.[N].from-link-name
    string    源连接名称
  jobs.[N].creation-user
    string    创建的用户。
  jobs.[N].creation-date
    integer    作业创建的时间，单位：毫秒。
  jobs.[N].update-date
    integer    作业最后更新的时间，单位：毫秒。
  jobs.[N].is_incre_job
    boolean    是否增量
  jobs.[N].flag
    integer    标记
  jobs.[N].files_read
    integer    已读文件数
  jobs.[N].update-user
    string    作业最后更新的用户。
  jobs.[N].external_id
    string    外部ID。
  jobs.[N].type
    string    作业类型
  jobs.[N].execute_start_date
    integer    执行_开始_日期。
  jobs.[N].delete_rows
    integer    删除行数
  jobs.[N].enabled
    boolean    是否激活连接
  jobs.[N].bytes_written
    integer    写入字节
  jobs.[N].id
    integer    作业ID
  jobs.[N].is_use_sql
    boolean    用户是否使用sql
  jobs.[N].update_rows
    integer    更新行数
  jobs.[N].group_name
    string    组_名称
  jobs.[N].bytes_read
    integer    读取字节
  jobs.[N].execute_update_date
    integer    执行_更新_日期。
  jobs.[N].write_rows
    integer    写入数据行数
  jobs.[N].rows_written
    integer    写入行数
  jobs.[N].rows_read
    integer    读取的行数
  jobs.[N].files_written
    integer    写入文件数
  jobs.[N].is_incrementing
    boolean    是否增量
  jobs.[N].execute_create_date
    integer    执行_创建_日期
  jobs.[N].status
    string    作业最后的执行状态：
    - BOOTING：启动中。
    - RUNNING：运行中。
    - SUCCEEDED：成功。
    - FAILED：失败。
    - NEW：未被执行。
  page_no
    integer    返回指定页号的作业
  page_size
    integer    每页作业数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "driver-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "throttlingConfig.numExtractors",
                "value": "1"
              },
              {
                "name": "throttlingConfig.submitToCluster",
                "value": "false"
              },
              {
                "name": "throttlingConfig.numLoaders",
                "value": "1"
              },
              {
                "name": "throttlingConfig.recordDirtyData",
                "value": "false"
              }
            ],
            "name": "throttlingConfig"
          },
          {
            "inputs": [],
            "name": "jarConfig"
          },
          {
            "inputs": [
              {
                "name": "schedulerConfig.isSchedulerJob",
                "value": "false"
              },
              {
                "name": "schedulerConfig.disposableType",
                "value": "NONE"
              }
            ],
            "name": "schedulerConfig"
          },
          {
            "inputs": [],
            "name": "transformConfig"
          },
          {
            "inputs": [
              {
                "name": "retryJobConfig.retryJobType",
                "value": "NONE"
              }
            ],
            "name": "retryJobConfig"
          }
        ]
      },
      "from-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "fromJobConfig.index",
                "value": "52est"
              },
              {
                "name": "fromJobConfig.type",
                "value": "est_array"
              },
              {
                "name": "fromJobConfig.columnList",
                "value": "array_f1_int:long\u0026array_f2_text:string\u0026array_f3_object:nested"
              },
              {
                "name": "fromJobConfig.splitNestedField",
                "value": "false"
              }
            ],
            "name": "fromJobConfig"
          }
        ]
      },
      "from-connector-name": "elasticsearch-connector",
      "from-link-name": "css",
      "job_type": "NORMAL_JOB",
      "name": "es_css",
      "to-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "toJobConfig.streamName",
                "value": "dis-lkGm"
              },
              {
                "name": "toJobConfig.separator",
                "value": "|"
              },
              {
                "name": "toJobConfig.columnList",
                "value": "1\u00262\u00263"
              }
            ],
            "name": "toJobConfig"
          }
        ]
      },
      "to-connector-name": "dis-connector",
      "to-link-name": "dis"
    }
  ],
  "page_no": 1,
  "page_size": 10,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
