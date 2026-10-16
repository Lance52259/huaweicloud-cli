# ImportGraph2

增量导入图数据。
> 为防止系统重启时，不能正常恢复导入图数据，建议在使用图期间，不要删除存储在OBS中的数据。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/import-graph`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --delimiter
    optional    string    body    csv格式文件字段分隔符，默认值为逗号（,）。list/set类型的字段内元素分隔符默认为分号（;）。
  --edgeset_format
    optional    string    body    边数据集格式。当前仅支持csv。
    
    默认为csv。
  --edgeset_path
    optional    string    body    边文件目录或边文件名。
  --log_dir
    optional    string    body    导入图日志存放目录，用于存储导入失败的数据和详细错入原因。
  --offline
    optional    boolean    body    是否离线导入，取值为true或者false，默认取false。
    
    - true 表示离线导入，导入速度较快，但导入过程中图处于锁定状态，不可读不可写。
    - false 表示在线导入，相对离线导入，在线导入速度略慢，但导入过程中图并未锁定，可读不可写。
  --parallel_edge.action
    optional    string    body    处理方式，取值为allow，ignore和override，默认为allow。
    
    - allow表示允许重复边。
    - ignore表示忽略之后的重复边。
    - override表示覆盖之前的重复边。
    图规格为（一千亿边）的图暂不支持该参数。
  --parallel_edge.ignore_label
    optional    boolean    body    重复边的定义，是否忽略Label。取值为true或者false，默认取true。
    
    - true 表示重复边定义不包含Label，即用<源点，终点>标记一条边，不包含Label。
    - false 表示重复边定义包含Label，即用<源点，终点，Label>标记一条边。
    图规格为（一千亿边）的图暂不支持该参数。
  --parallel_edge.sort_key_column
    optional    string    body    sortKey在边文件中的位置，当前仅支持"lastColumn"，边文件中无sortKey时，不传此参数。
  --schema_path
    optional    string    body    新增数据的元数据文件路径。
  --trim_quote
    optional    string    body    csv格式文件字段包围符，默认值为双引号（"）。用来包围一个字段，如字段中含有分隔符或者换行等。
  --vertexset_format
    optional    string    body    点数据集格式。当前仅支持csv。
    
    默认为csv。
  --vertexset_path
    optional    string    body    点文件目录或点文件名。
```

## 请求示例

1. 执行 `hcloud GES ImportGraph2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ImportGraph2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delimiter": "value",
    "edgeset_format": "value",
    "edgeset_path": "value",
    "log_dir": "value",
    "offline": true,
    "parallel_edge": {
      "action": "value",
      "ignore_label": true,
      "sort_key_column": "value"
    },
    "schema_path": "value",
    "trim_quote": "value",
    "vertexset_format": "value",
    "vertexset_path": "value"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GES ImportGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    执行该异步任务的jobId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "b4f2e9a0-0439-4edd-a3ad-199bb523b613"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8013",
  "error_msg": "parameter format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
