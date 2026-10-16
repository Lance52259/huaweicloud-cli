# ListJobParameters

查询任务的参数配置列表信息
- 仅engine_type为mysql、mysql-to-pgl、mysql-to-gaussdbv5、mysql-to-gaussdbv5ha、mysql-to-dws、mysql-to-taurus、mysql-to-kafka、mysql-to-elasticsearch、mysql-to-oracle且任务状态只能为配置中、全量中、增量中、全量失败、增量失败、暂停中的实时同步任务支持。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/configurations`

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
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --name
    optional    string    query    根据参数名查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset 大于等于 0。默认为0
```

## 请求示例

1. 执行 `hcloud DRS ListJobParameters/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListJobParameters/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DRS ListJobParameters/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  parameter_config_list.[N].name
    string    参数名称
  parameter_config_list.[N].value
    string    参数值
  parameter_config_list.[N].default_value
    string    参数默认值
  parameter_config_list.[N].value_range
    string    参数值范围，如Integer取值0-1、Boolean取值true|false等。
  parameter_config_list.[N].is_need_restart
    boolean    是否需要重启。默认为true, “false”表示否。“true”表示是。
  parameter_config_list.[N].description
    string    参数描述。
  parameter_config_list.[N].created_at
    string    创建时间，例如：2023-01-20T07:18:26Z
  parameter_config_list.[N].updated_at
    string    更新时间，例如：2023-03-01T09:42:02Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "parameter_config_list": [
    {
      "created_at": "2020-09-01T18:50:20Z",
      "default_value": "10",
      "description": "The number of threads that write data to the target database during the full stage",
      "is_need_restart": true,
      "name": "applier_thread_num",
      "updated_at": "2020-09-01T18:50:20Z",
      "value": "20",
      "value_range": "1-512"
    },
    {
      "created_at": "2020-09-01T18:50:20Z",
      "default_value": "10",
      "description": "The number of threads reading data from the source database during the full volume stage",
      "is_need_restart": true,
      "name": "read_task_num",
      "updated_at": "2020-09-01T18:50:20Z",
      "value": "20",
      "value_range": "1-512"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
