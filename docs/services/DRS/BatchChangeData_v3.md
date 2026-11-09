# BatchChangeData

数据复制服务支持对同步的对象进行加工，即可以为选择的对象添加规则。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-transformation`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchChangeData/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchChangeData/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "config_transformation": {
          "col_names": "string",
          "db_name": "string",
          "db_table_name": "string",
          "indexs": "string",
          "prim_key_or_index": "string",
          "table_name": "string",
          "values": "string"
        },
        "job_id": "string",
        "object_info": [
          {
            "id": "string",
            "select": "string"
          }
        ],
        "transformation_info": {
          "transformation_type": "contentConditionalFilter",
          "value": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchChangeData/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
