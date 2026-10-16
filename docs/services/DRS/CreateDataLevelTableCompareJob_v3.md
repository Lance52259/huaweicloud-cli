# CreateDataLevelTableCompareJob

创建数据级表对比任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/{{job_id}}/table/compare`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --type
    required    string    body    对比类型。
    - lines：行数对比
    - contents：内容对比
    - random：抽样对比，当前仅支持gaussdbv5、gaussdbv5-to-postgresql、gaussdbv5ha-to-postgresql链路。
  --compare_mode
    optional    string    body    数据级对比模式，取值为空时需要在compare_object或者compare_object_with_token传对象信息，quick_comparison-快速对比。
    取值：quick_comparison
  --compare_object.[N].db_name
    optional    string    body    库名。
  --compare_object.[N].table_name.[N]
    optional    array<string>    body    该库下的表名列表。
  --compare_object_with_token.[N].db_name
    optional    string    body    库名。
  --compare_object_with_token.[N].table_name_with_token.[N].max_token
    optional    string    body    该表的max token。
  --compare_object_with_token.[N].table_name_with_token.[N].min_token
    optional    string    body    该表的min token。
  --compare_object_with_token.[N].table_name_with_token.[N].table_name
    optional    string    body    表名。
  --compare_task_num
    optional    integer    body    对比任务线程数量，当前仅cloudDataGuard-cassandra和cloudDataGuard-gausscassandra-to-gausscassandra链路支持。
  --compare_transformation_infos.[N].object_info.[N].id
    optional    string    body    两层数据库场景：
    数据库名称和数据库表名称，例如格式为t_auto_db-*-*-users，其中t_auto_db为数据库名称，users为表名称。
    
    三层数据库场景：
    数据库名称、数据库schema名称、数据库表名称，例如格式为t_auto_db-*-*-schema1-*-*-users，其中t_auto_db为数据库名称，schema1为数据库schema名称，users为表名称。
  --compare_transformation_infos.[N].transformation_info.transformation_type
    optional    string    body    加工规则，值为contentConditionalFilter。
  --compare_transformation_infos.[N].transformation_info.value
    optional    string    body    过滤条件，值为sql条件语句，例如id>100，长度限制256。
  --options.{*}
    optional    string    body    对比配置项，key-value形式。
    内容对比支持以下配置项：
    -	对比方式配置，key：contentCompareType，value：dynamic表示动态对比，static表示静态对比。
    -	lob字段对比类型配置，key：lobCompare，value：ignore表示忽略，length表示长度对比。
    
    行数对比支持以下配置项：
    -	对比策略配置，多表归一情况下适用，key：comparePolicy，value：normal表示正常对比，manyToOne表示多对一对比。
  --proportion_value
    optional    number    body    抽样比例，对比类型为抽样对比时填写。
  --start_time
    optional    string    body    对比任务启动时间，时间戳格式，取值为空代表立即启动。
```

## 请求示例

1. 执行 `hcloud DRS CreateDataLevelTableCompareJob/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateDataLevelTableCompareJob/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "compare_mode": "value",
    "compare_object": [
      {
        "db_name": "value",
        "table_name": [
          {}
        ]
      }
    ],
    "compare_object_with_token": [
      {
        "db_name": "value",
        "table_name_with_token": [
          {
            "max_token": "value",
            "min_token": "value",
            "table_name": "value"
          }
        ]
      }
    ],
    "compare_task_num": 1,
    "compare_transformation_infos": [
      {
        "object_info": [
          {
            "id": "value"
          }
        ],
        "transformation_info": {
          "transformation_type": "value",
          "value": "value"
        }
      }
    ],
    "options": {
      "{*}": "value"
    },
    "proportion_value": 1,
    "start_time": "value",
    "type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CreateDataLevelTableCompareJob/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    对比任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "6a0deb4a-ce39-449b-8c49-e0eed954c155"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of jobId is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
