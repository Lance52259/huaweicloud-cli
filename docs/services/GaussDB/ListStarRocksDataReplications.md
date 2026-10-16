# ListStarRocksDataReplications

查询StarRocks数据同步状态信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --limit
    optional    string    query    查询记录数。每页查询数据同步任务的数量。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ListStarRocksDataReplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListStarRocksDataReplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ListStarRocksDataReplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    string    查询数据同步任务数。
  replications.[N].source_database
    string    TaurusDB数据库。
  replications.[N].target_database
    string    目标数据库。
  replications.[N].task_name
    string    同步任务名。
  replications.[N].status
    string    当前状态。Yes:正常;No:异常。
  replications.[N].stage
    string    同步阶段。wait:等待同步;incremental:增量同步;full:全量同步;cancelled:删除;paused:暂停同步。
  replications.[N].percentage
    string    进度百分比。
  replications.[N].catchup_stage
    string    追赶阶段。wait:等待同步;incremental:增量同步;full:全量同步;cancelled:删除;paused:暂停同步。
  replications.[N].catchup_percentage
    string    追赶进度百分比。
  ext_text
    string    扩展字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ext_text": null,
  "replications": [
    {
      "catchup_percentage": 0,
      "catchup_stage": null,
      "percentage": 100,
      "source_database": "source_database",
      "stage": "Incremental",
      "status": "Yes",
      "target_database": "target_database",
      "task_name": "task_name"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
