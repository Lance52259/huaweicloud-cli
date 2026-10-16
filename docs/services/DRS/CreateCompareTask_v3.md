# CreateCompareTask

创建对比任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/create-compare-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --job_id
    required    string    body    任务id。
  --data_level_compare_info.compare_mode
    optional    string    body    数据级对比模式，取值为空时需要在compare_object_infos或者compare_object_infos_with_token传对象信息，quick_comparison-快速对比，需要加入该功能的白名单才能使用。
  --data_level_compare_info.compare_object_infos.[N].db_name
    optional    string    body    库名。
  --data_level_compare_info.compare_object_infos.[N].table_name.[N]
    optional    array<string>    body    该库下的表名列表。
  --data_level_compare_info.compare_object_infos_with_token.[N].db_name
    optional    string    body    库名。
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].max_token
    optional    string    body    该表的max token。
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].min_token
    optional    string    body    该表的min token。
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].table_name
    optional    string    body    表名。
  --data_level_compare_info.compare_type
    optional    string    body    数据级对比类型，lines-行对比,contents-内容对比。
  --data_level_compare_info.conflict_policy
    optional    string    body    一个任务只允许有一个未完成的数据级对比任务，该字段决定对未完成数据级对比任务的处理方式。cancel-取消后重新创建,keep-保持未完成的不再创建。
  --data_level_compare_info.start_time
    optional    string    body    对比任务启动时间，取值为空代表立即启动。
  --object_level_compare_type
    optional    string    body    对象级对比类型，取值为空代表不创建对象级对比。object_level_compare_type和data_level_compare_info都为空时，只查询已创建的对比任务列表。
```

## 请求示例

1. 执行 `hcloud DRS CreateCompareTask/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateCompareTask/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_level_compare_info": {
      "compare_mode": "value",
      "compare_object_infos": [
        {
          "db_name": "value",
          "table_name": [
            {}
          ]
        }
      ],
      "compare_object_infos_with_token": [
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
      "compare_type": "value",
      "conflict_policy": "value",
      "start_time": "value"
    },
    "job_id": "value",
    "object_level_compare_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CreateCompareTask/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
  object_level_compare_create_result.compare_task_id
    string    对比任务创建成功后，返回对比任务的id，用于查询该对比任务的结果。
  object_level_compare_create_result.error_code
    string    错误码。
  object_level_compare_create_result.error_msg
    string    错误信息。
  data_level_compare_create_result.compare_task_id
    string    对比任务创建成功后，返回对比任务的id，用于查询该对比任务的结果。
  data_level_compare_create_result.error_code
    string    错误码。
  data_level_compare_create_result.error_msg
    string    错误信息。
  error_code
    string    错误码。
  error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_level_compare_create_result": {
    "compare_task_id": "08cad1f8-9de2-42fa-b8ce-6c36daf730f6"
  },
  "job_id": "94800607-3cd8-4f7d-a340-63a10f8jb502",
  "object_level_compare_create_result": {
    "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
