# ListSimBatches

A DRF ViewSet for Batch.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/batches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_image_version
    optional    string    query    算法镜像版本
  --algorithm_name
    optional    string    query    算法名称
  --batch_config_id
    optional    integer    query    关联batch配置
  --description
    optional    string    query    描述
  --generalization_id
    optional    integer    query    泛化任务id
  --id
    optional    integer    query    -
  --limit
    optional    integer    query    Number of results to return per page.
  --name
    optional    string    query    -
  --offset
    optional    integer    query    The initial index from which to return the results.
  --ordering
    optional    string    query    Which field to use when ordering the results.
  --search
    optional    string    query    A search term.
  --status
    optional    integer    query    任务状态
```

## 请求示例

1. 执行 `hcloud Octopus ListSimBatches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimBatches --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_image_version": "value",
    "algorithm_name": "value",
    "batch_config_id": 1,
    "description": "value",
    "generalization_id": 1,
    "id": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "ordering": "value",
    "search": "value",
    "status": 1
  }
}
```

```bash
hcloud Octopus ListSimBatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results
    array    -
  results.algorithm_image
    string    关联算法镜像
  results.algorithm_image_version
    string    关联算法镜像版本
  results.algorithm_name
    string    关联算法名称
  results.batch_config
    string    关联batch配置
  results.created_at
    number    -
  results.description
    string    文本描述
  results.designated_simulation_ids
    array    用户指定重跑子任务ids
  results.ended_at
    number    任务结束时间
  results.fail
    integer    子任务失败数量
  results.id
    integer    -
  results.name
    string    名称
  results.passing_score
    integer    融合评测通过分数
  results.simulation_size
    integer    子任务数量
  results.started_at
    number    任务开始时间
  results.status
    object    任务状态
    
    * `0` - Success
    * `1` - Pending
    * `2` - Scheduling
    * `3` - Running
    * `4` - Canceled
    * `5` - All Fail
    * `6` - Partial Fail
    * `7` - Start Fail
    * `8` - K8S Conflict
    * `10` - Not Run
    * `11` - Cpu Not Enough
    * `12` - Mem Not Enough
    * `13` - Gpu Not Enough
    * `14` - Init K8S Fail
    * `31` - Timeout
    * `32` - Unknown
    * `100` - Init
    * `101` - Init Fail
    * `102` - Task Lost
    * `103` - Task Interrupted
    * `104` - Queue
    * `105` - Alg Img Not Found
    * `106` - Eva Img Not Found
    * `107` - Sim Img Not Found
  results.success
    integer    子任务成功数量
  results.updated_at
    number    -
  results.url
    string    -
  results.user_id
    string    用户id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next": "string",
  "previous": "string",
  "results": [
    {
      "algorithm_image": "string",
      "algorithm_image_version": "string",
      "algorithm_name": "string",
      "batch_config": "string",
      "created_at": 0,
      "description": "string",
      "designated_simulation_ids": [
        0
      ],
      "ended_at": 0,
      "fail": 0,
      "id": 0,
      "name": "string",
      "passing_score": 0,
      "simulation_size": 0,
      "started_at": 0,
      "status": {},
      "success": 0,
      "updated_at": 0,
      "url": "string",
      "user_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
