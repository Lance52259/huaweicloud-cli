# ListExtraColumns

查询数据加工对象的附加列信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/extra-column-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --fetch_all
    optional    boolean    query    是否查询所有数据，值为"true"时会使得offset和limit参数失效并返回所有记录，默认值为"false"。
  --is_only_show_sent
    optional    boolean    query    是否仅查询已下发的加工对象，默认为否。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认为10。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录，默认为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ListExtraColumns/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListExtraColumns/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "fetch_all": true,
    "is_only_show_sent": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ListExtraColumns/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    列表中的项目总数，与分页无关。
  column_process_objects.[N].object_source_names.[N]
    array<string>    选择的源库对象名
  column_process_objects.[N].object_alias_name
    string    映射后的对象名
  column_process_objects.[N].is_sent
    boolean    附加列是否已下发
  column_process_objects.[N].extra_column_infos.[N].column_type
    string    列类型
    取值：default_value，create_time，update_time，expression，server_database_table
  column_process_objects.[N].extra_column_infos.[N].column_name
    string    列名称
  column_process_objects.[N].extra_column_infos.[N].column_value
    string    列填充值
  column_process_objects.[N].extra_column_infos.[N].data_type
    string    填充列的数据类型
    取值：int，long，varchar(256)，varchar(191)，datetime，timestamp
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "column_process_objects": [
    {
      "extra_column_infos": [
        {
          "column_name": "test_add_column",
          "column_type": "ADDITIONALCOLUMN,default_value",
          "column_value": "11",
          "data_type": "int"
        }
      ],
      "is_sent": true,
      "object_alias_name": "zc01-*-*-test_add_clolumn",
      "object_source_names": [
        "zc01-*-*-test_add_clolumn"
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
