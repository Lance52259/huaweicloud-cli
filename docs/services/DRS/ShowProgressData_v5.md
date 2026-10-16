# ShowProgressData

查询不同迁移对象类型的迁移进度。
说明：
- 目前仅MySQL->MySQL、MySQL->GaussDB(for MySQL)、MongoDB->DDS、DDS->MongoDB的实时迁移和所有实时同步链路支持查看迁移明细。
- 在任务未结束前，不能修改源库和目标库的所有用户、密码和用户权限等。
- 全量、增量完成不代表任务结束，如果存在触发器和事件将会进行迁移。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/progress-data/{{type}}`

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
    required    string    path    迁移对象类型。
    - table
    - event
    - table_structure
    - procedure
    - view
    - function
    - database
    - trigger
    - table_indexs
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
  --search_name
    optional    string    query    需要过滤的源库对象名称
```

## 请求示例

1. 执行 `hcloud DRS ShowProgressData/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowProgressData/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value",
    "type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search_name": "value"
  }
}
```

```bash
hcloud DRS ShowProgressData/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  create_time
    string    数据生成时间，UTC时间，例如：2020-09-01T18:50:20.200Z
  flow_compare_data.[N].src_db
    string    源数据库名称。
  flow_compare_data.[N].src_tb
    string    源对象名称。
  flow_compare_data.[N].dst_db
    string    目标数据库名称。
  flow_compare_data.[N].dst_tb
    string    目标对象名称。
  flow_compare_data.[N].progress
    integer    进度，1-100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "create_time": "2020-09-01T18:50:20.200Z",
  "flow_compare_data": [
    {
      "dst_db": "c",
      "dst_tb": "d",
      "progress": 10,
      "src_db": "a",
      "src_tb": "b"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
