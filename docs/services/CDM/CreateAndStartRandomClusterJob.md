# CreateAndStartRandomClusterJob

随机集群创建作业并执行接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言。
  --clusters.[N]
    required    array<string>    body    CDM集群ID列表，系统会从里面随机选择一个开机状态的集群，在该集群中创建作业并执行作业。
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].name
    required    string    body    参数名
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].value
    required    object    body    参数值
  --jobs.[N].driver-config-values.configs.[N].name
    required    string    body    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  --jobs.[N].from-config-values.configs.[N].inputs.[N].name
    required    string    body    参数名
  --jobs.[N].from-config-values.configs.[N].inputs.[N].value
    required    object    body    参数值
  --jobs.[N].from-config-values.configs.[N].name
    required    string    body    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  --jobs.[N].from-connector-name
    required    string    body    源端连接类型
  --jobs.[N].from-link-name
    required    string    body    源连接名称
  --jobs.[N].job_type
    required    string    body    作业类型：
    - NORMAL_JOB：表/文件迁移。
    - BATCH_JOB：整库迁移。
    - SCENARIO_JOB：场景迁移。
  --jobs.[N].name
    required    string    body    作业名称，长度在1到240个字符之间
  --jobs.[N].to-config-values.configs.[N].inputs.[N].name
    required    string    body    参数名
  --jobs.[N].to-config-values.configs.[N].inputs.[N].value
    required    object    body    参数值
  --jobs.[N].to-config-values.configs.[N].name
    required    string    body    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  --jobs.[N].to-connector-name
    required    string    body    目的端连接类型
  --jobs.[N].to-link-name
    required    string    body    目的端连接名称
  --jobs.[N].bytes_read
    optional    integer    body    读取字节
  --jobs.[N].bytes_written
    optional    integer    body    写入字节
  --jobs.[N].creation-date
    optional    integer    body    作业创建的时间，单位：毫秒。
  --jobs.[N].creation-user
    optional    string    body    创建的用户。
  --jobs.[N].delete_rows
    optional    integer    body    删除行数
  --jobs.[N].driver-config-values.configs.[N].id
    optional    integer    body    配置ID
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].type
    optional    string    body    值类型
  --jobs.[N].driver-config-values.configs.[N].type
    optional    string    body    配置类型
  --jobs.[N].driver-config-values.extended-configs.name
    optional    string    body    扩展参数属性名称
  --jobs.[N].driver-config-values.extended-configs.value
    optional    string    body    cdm-base64编码后的值
  --jobs.[N].enabled
    optional    boolean    body    是否激活连接
  --jobs.[N].execute_create_date
    optional    integer    body    执行_创建_日期
  --jobs.[N].execute_start_date
    optional    integer    body    执行_开始_日期。
  --jobs.[N].execute_update_date
    optional    integer    body    执行_更新_日期。
  --jobs.[N].external_id
    optional    string    body    外部ID。
  --jobs.[N].files_read
    optional    integer    body    已读文件数
  --jobs.[N].files_written
    optional    integer    body    写入文件数
  --jobs.[N].flag
    optional    integer    body    标记
  --jobs.[N].from-config-values.configs.[N].id
    optional    integer    body    配置ID
  --jobs.[N].from-config-values.configs.[N].inputs.[N].type
    optional    string    body    值类型
  --jobs.[N].from-config-values.configs.[N].type
    optional    string    body    配置类型
  --jobs.[N].from-config-values.extended-configs.name
    optional    string    body    扩展参数属性名称
  --jobs.[N].from-config-values.extended-configs.value
    optional    string    body    cdm-base64编码后的值
  --jobs.[N].group_name
    optional    string    body    组_名称
  --jobs.[N].id
    optional    integer    body    作业ID
  --jobs.[N].is_incre_job
    optional    boolean    body    是否增量
  --jobs.[N].is_incrementing
    optional    boolean    body    是否增量
  --jobs.[N].is_use_sql
    optional    boolean    body    用户是否使用sql
  --jobs.[N].rows_read
    optional    integer    body    读取的行数
  --jobs.[N].rows_written
    optional    integer    body    写入行数
  --jobs.[N].status
    optional    string    body    作业最后的执行状态：
    - BOOTING：启动中。
    - RUNNING：运行中。
    - SUCCEEDED：成功。
    - FAILED：失败。
    - NEW：未被执行。
  --jobs.[N].to-config-values.configs.[N].id
    optional    integer    body    配置ID
  --jobs.[N].to-config-values.configs.[N].inputs.[N].type
    optional    string    body    值类型
  --jobs.[N].to-config-values.configs.[N].type
    optional    string    body    配置类型
  --jobs.[N].to-config-values.extended-configs.name
    optional    string    body    扩展参数属性名称
  --jobs.[N].to-config-values.extended-configs.value
    optional    string    body    cdm-base64编码后的值
  --jobs.[N].type
    optional    string    body    作业类型
  --jobs.[N].update-date
    optional    integer    body    作业最后更新的时间，单位：毫秒。
  --jobs.[N].update-user
    optional    string    body    作业最后更新的用户。
  --jobs.[N].update_rows
    optional    integer    body    更新行数
  --jobs.[N].write_rows
    optional    integer    body    写入数据行数
```

## 请求示例

1. 执行 `hcloud CDM CreateAndStartRandomClusterJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM CreateAndStartRandomClusterJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "clusters": [
      {}
    ],
    "jobs": [
      {
        "bytes_read": 1,
        "bytes_written": 1,
        "creation-date": 1,
        "creation-user": "value",
        "delete_rows": 1,
        "driver-config-values": {
          "configs": [
            {
              "id": 1,
              "inputs": [
                {
                  "name": "value",
                  "type": "value",
                  "value": "value"
                }
              ],
              "name": "value",
              "type": "value"
            }
          ],
          "extended-configs": {
            "name": "value",
            "value": "value"
          }
        },
        "enabled": true,
        "execute_create_date": 1,
        "execute_start_date": 1,
        "execute_update_date": 1,
        "external_id": "value",
        "files_read": 1,
        "files_written": 1,
        "flag": 1,
        "from-config-values": {
          "configs": [
            {
              "id": 1,
              "inputs": [
                {
                  "name": "value",
                  "type": "value",
                  "value": "value"
                }
              ],
              "name": "value",
              "type": "value"
            }
          ],
          "extended-configs": {
            "name": "value",
            "value": "value"
          }
        },
        "from-connector-name": "value",
        "from-link-name": "value",
        "group_name": "value",
        "id": 1,
        "is_incre_job": true,
        "is_incrementing": true,
        "is_use_sql": true,
        "job_type": "value",
        "name": "value",
        "rows_read": 1,
        "rows_written": 1,
        "status": "value",
        "to-config-values": {
          "configs": [
            {
              "id": 1,
              "inputs": [
                {
                  "name": "value",
                  "type": "value",
                  "value": "value"
                }
              ],
              "name": "value",
              "type": "value"
            }
          ],
          "extended-configs": {
            "name": "value",
            "value": "value"
          }
        },
        "to-connector-name": "value",
        "to-link-name": "value",
        "type": "value",
        "update-date": 1,
        "update-user": "value",
        "update_rows": 1,
        "write_rows": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CDM CreateAndStartRandomClusterJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  submissions.[N].isIncrementing
    boolean    作业是否为增量迁移
  submissions.[N].delete_rows
    integer    删除数据行数
  submissions.[N].update_rows
    integer    更新数据行数
  submissions.[N].write_rows
    integer    写入数据行数
  submissions.[N].submission-id
    integer    作业提交id
  submissions.[N].job-name
    string    作业名称
  submissions.[N].creation-user
    string    创建用户
  submissions.[N].creation-date
    integer    创建时间，单位：毫秒。
  submissions.[N].execute-date
    integer    执行时间
  submissions.[N].progress
    number    作业进度，失败时为“-1”，其它情况为0～100
  submissions.[N].status
    string    作业状态：
    - BOOTING：启动中。
    - FAILURE_ON_SUBMIT：提交失败。
    - RUNNING：运行中。
    - SUCCEEDED：成功。
    - FAILED：失败。
    - UNKNOWN：未知。
    - NEVER_EXECUTED：未被执行
  submissions.[N].isStopingIncrement
    string    是否停止增量迁移
  submissions.[N].is-execute-auto
    boolean    是否定时执行作业
  submissions.[N].last-update-date
    integer    作业最后更新时间
  submissions.[N].last-update-user
    string    最后更新作业状态的用户
  submissions.[N].isDeleteJob
    boolean    作业执行完成后是否删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "submissions": [
    {
      "creation-date": 1635909057030,
      "creation-user": "mwx5316849",
      "delete_rows": 0,
      "is-execute-auto": false,
      "isDeleteJob": false,
      "isIncrementing": false,
      "isStopingIncrement": "",
      "job-name": "obs2obs-03",
      "last-update-date": 1635909057030,
      "last-update-user": "mwx5316849",
      "progress": 0,
      "status": "PENDING",
      "submisson-id": 13,
      "update_rows": 0,
      "write_rows": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
