# BatchChangeData

数据复制服务支持对同步的对象进行加工，即可以为选择的对象添加规则。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-transformation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].transformation_info.transformation_type
    required    string    body    - 生成加工规则值为contentConditionalFilter
    - 生成配置规则值为configConditionalFilter
  --jobs.[N].transformation_info.value
    required    string    body    过滤条件，生成加工规则值为sql条件语句，生成配置规则值为config。长度限制256。
  --jobs.[N].config_transformation.col_names
    optional    string    body    列名。长度限制256。
  --jobs.[N].config_transformation.db_name
    optional    string    body    库名。长度限制256。
  --jobs.[N].config_transformation.db_table_name
    optional    string    body    库名.表名。
  --jobs.[N].config_transformation.indexs
    optional    string    body    优化查询所需的索引。长度限制256。
  --jobs.[N].config_transformation.prim_key_or_index
    optional    string    body    主键或唯一索引。长度限制256。
  --jobs.[N].config_transformation.table_name
    optional    string    body    表名。长度限制256。
  --jobs.[N].config_transformation.values
    optional    string    body    过滤条件。长度限制256。
  --jobs.[N].job_id
    optional    string    body    任务id
  --jobs.[N].object_info.[N].id
    optional    string    body    数据库对象和数据库表名称，例如格式为hec-*-*-drs_test1。
  --jobs.[N].object_info.[N].select
    optional    string    body    是否选择高级配置，值为true。
```

## 请求示例

1. 执行 `hcloud DRS BatchChangeData/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchChangeData/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "config_transformation": {
          "col_names": "value",
          "db_name": "value",
          "db_table_name": "value",
          "indexs": "value",
          "prim_key_or_index": "value",
          "table_name": "value",
          "values": "value"
        },
        "job_id": "value",
        "object_info": [
          {
            "id": "value",
            "select": "value"
          }
        ],
        "transformation_info": {
          "transformation_type": "value",
          "value": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchChangeData/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    任务id
  results.[N].status
    string    状态
  results.[N].error_code
    string    错误码
  results.[N].error_msg
    string    错误信息
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "e894593d-5e0a-4652-af7e-1b0c239jb201",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
