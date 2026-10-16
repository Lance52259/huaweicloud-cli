# ListBackups2

查询备份列表。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页资源数量的最大值，默认为10。
  --offset
    optional    integer    query    本次请求的起始位置，默认为0。
```

## 请求示例

```bash
hcloud GES ListBackups2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_count
    integer    备份总个数。请求失败时，字段为空。
  backup_list.[N].id
    string    备份ID。
  backup_list.[N].name
    string    备份名称。
  backup_list.[N].backup_method
    string    备份方法，取值为auto或manual。
  backup_list.[N].graph_id
    string    备份关联的图ID。
  backup_list.[N].graph_name
    string    备份关联的图Name。
  backup_list.[N].graph_status
    string    备份关联的图状态。
  backup_list.[N].graph_size_type_index
    string    备份关联的图规格。
  backup_list.[N].data_store_version
    string    备份关联的图版本。
  backup_list.[N].arch
    string    备份关联的图CPU架构。
  backup_list.[N].status
    string    备份状态。
    
    - backing_up：备份中
    - success：备份成功
    - failed：备份失败
  backup_list.[N].start_timestamp
    integer    备份开始时间戳。
  backup_list.[N].start_time
    string    备份开始时间。
  backup_list.[N].end_timestamp
    integer    备份结束时间戳。
  backup_list.[N].end_time
    string    备份结束时间。
  backup_list.[N].size
    integer    备份文件大小，单位为MB。
  backup_list.[N].duration
    integer    备份时间，单位为秒。
  backup_list.[N].encrypted
    boolean    是否加密。true表示加密，默认值为"false"，不加密。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_count": 3,
  "backup_list": [
    {
      "arch": "x86_64",
      "backup_method": "manual",
      "data_store_version": "2.2.21",
      "duration": 54,
      "encrypted": false,
      "end_time": "2021-06-08T13:56:08",
      "end_timestamp": 1623160568000,
      "graph_id": "4c5f882d-a813-4d78-a8e3-6d3212ddd121",
      "graph_name": "ges060803_nodelete",
      "graph_size_type_index": "1",
      "graph_status": "200",
      "id": "ada3e720-ab87-48cb-bff7-3ec5ae1a9652",
      "name": "ges060803_nodelete-20210608135513",
      "size": 1,
      "start_time": "2021-06-08T13:55:13",
      "start_timestamp": 1623160513000,
      "status": "success"
    },
    {
      "arch": "x86_64",
      "backup_method": "auto",
      "data_store_version": "2.2.21",
      "duration": 0,
      "encrypted": false,
      "end_time": "2021-06-09T12:33:24",
      "end_timestamp": 1623242004000,
      "graph_id": "4c5f882d-a813-4d78-a8e3-6d3212ddd121",
      "graph_name": "ges060803_nodelete",
      "graph_size_type_index": "1",
      "graph_status": "200",
      "id": "7ed3f51d-816d-4651-9129-fe21b64b5c91",
      "name": "ges060803_nodelete_20210609203323_auto",
      "size": 1,
      "start_time": "2021-06-09T12:33:24",
      "start_timestamp": 1623242004000,
      "status": "success"
    },
    {
      "arch": "x86_64",
      "backup_method": "manual",
      "data_store_version": "2.2.23",
      "duration": 53,
      "encrypted": false,
      "end_time": "2021-06-08T13:56:17",
      "end_timestamp": 1623160577000,
      "graph_id": "9b9a05c2-0cdb-41ac-b55f-93caffb0519a",
      "graph_name": "ges060802_nodelete",
      "graph_size_type_index": "0",
      "graph_status": "400",
      "id": "604bfb46-04dd-45fc-a9ae-df24a0705b9d",
      "name": "ges060802_nodelete-20210608135523",
      "size": 1,
      "start_time": "2021-06-08T13:55:24",
      "start_timestamp": 1623160524000,
      "status": "success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
