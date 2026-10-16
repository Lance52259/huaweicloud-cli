# ListTaskTableReferenceDetail

查询表被作业（调度中）引用详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/task-table-references`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --db_type
    required    string    query    数据库类型，仅支持DLI，HIVE，SPARK。
  --table_name
    required    string    query    表名。
  --cluster_name
    optional    string    query    集群名称。
  --data_base_name
    optional    string    query    数据库名称。
  --execute_user
    optional    string    query    作业执行用户。
  --io_type
    optional    integer    query    输入输出类型：
    - 0: 读表
    - 1: 写表
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。默认值: 20。
  --offset
    optional    integer    query    分页的起始页，取值范围大于等于0。默认值: 0。
  --owner
    optional    string    query    作业责任人。
  --workspace_name
    optional    string    query    工作空间名称。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListTaskTableReferenceDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListTaskTableReferenceDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "data_base_name": "value",
    "db_type": "value",
    "execute_user": "value",
    "io_type": 1,
    "limit": 1,
    "offset": 1,
    "owner": "value",
    "table_name": "value",
    "workspace_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListTaskTableReferenceDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    引用的作业数量。
  task_table_detail_list.[N].job_id
    integer    作业id。
  task_table_detail_list.[N].job_name
    string    作业名。
  task_table_detail_list.[N].db_type
    string    数据库类型。
  task_table_detail_list.[N].data_base
    string    数据库名。
  task_table_detail_list.[N].table_name
    string    数据表名。
  task_table_detail_list.[N].cluster_name
    string    集群名称。
  task_table_detail_list.[N].workspace_name
    string    作业的工作空间名。
  task_table_detail_list.[N].workspace_id
    string    作业的工作空间Id。
  task_table_detail_list.[N].owner
    string    作业责任人。
  task_table_detail_list.[N].last_submit_time
    integer    作业最后提交时间。
  task_table_detail_list.[N].io_type
    integer    作业和表的关系，0表示作业是读表，1表示作业写表。
  task_table_detail_list.[N].is_dynamic
    boolean    是否是动态表。
  task_table_detail_list.[N].execute_user
    string    作业执行用户。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_table_detail_list": [
    {
      "cluster_name": "cluster_test",
      "data_base": "default",
      "db_type": "HIVE",
      "execute_user": "ei_dlf_l00341563",
      "io_type": 0,
      "is_dynamic": false,
      "job_id": 935353,
      "job_name": "job_test",
      "last_submit_time": 1714054860000,
      "owner": "ei_dlf_l00341563",
      "table_name": "test_table",
      "workspace_id": "0833a5737480d53b2f25c010dc1a7b88",
      "workspace_name": "workspace_test"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
