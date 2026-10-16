# ListSimSimulations

List simulations data.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/simulations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_name
    optional    string    query    算法名称
  --batch_id
    optional    integer    query    关联batch
  --batch_name
    optional    string    query    任务名称
  --id
    optional    integer    query    -
  --label
    optional    number    query    场景标签
  --limit
    optional    integer    query    每页返回的结果数
  --offset
    optional    integer    query    要从中返回结果的初始索引
  --ordering
    optional    string    query    使用哪个字段排序结果
  --scenario_resource_id
    optional    integer    query    场景资源id
  --scenario_resource_type
    optional    integer    query    场景资源类型
  --status
    optional    integer    query    子任务状态
    
    * `0` - Success  成功
    * `1` - Pending  等待中
    * `2` - Scheduling  调度
    * `3` - Running  运行
    * `4` - Canceled  取消
    * `10` - Prepare Fail  准备失败
    * `11` - Controller Fail  控制失败
    * `12` - License Fail  许可失效
    * `13` - Simulator Fail  仿真器失败
    * `14` - Algorithm Fail  算法失败
    * `15` - Evaluation Fail  评测失败
    * `16` - Evicted  丢失
    * `31` - Timeout  超时
    * `32` - Unknown  未知
```

## 请求示例

1. 执行 `hcloud Octopus ListSimSimulations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimSimulations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_name": "value",
    "batch_id": 1,
    "batch_name": "value",
    "id": 1,
    "label": 1,
    "limit": 1,
    "offset": 1,
    "ordering": "value",
    "scenario_resource_id": 1,
    "scenario_resource_type": 1,
    "status": 1
  }
}
```

```bash
hcloud Octopus ListSimSimulations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回子任务总数
  next
    string    -
  previous
    string    -
  results
    array    -
  results.algorithm_image_version
    string    关联算法镜像版本
  results.algorithm_name
    string    关联算法名称
  results.batch
    string    关联batch
  results.batch_name
    string    任务名称
  results.created_at
    number    -
  results.custom_evaluation_image
    string    关联评测镜像
  results.datahub
    boolean    是否使用datahub
  results.ended_at
    number    子任务结束时间
  results.evaluation
    object    反馈的子任务评测信息
  results.evaluation.avgSpeed
    number    平均速度
  results.evaluation.distance
    number    里程
  results.evaluation.metrics
    array    评测指标
  results.evaluation.metrics.displayName
    string    评测指标名称
  results.evaluation.metrics.importance
    string    评测指标重要度
  results.evaluation.metrics.module
    string    评测算法模块
  results.evaluation.metrics.performance
    string    评测性能类别
  results.evaluation.metrics.source
    string    评测指标来源
  results.evaluation.metrics.status
    string    评测结果状态
  results.evaluation.metrics.type
    string    评测指标类型
  results.evaluation.reachTime
    number    到达时间
  results.evaluation.score
    number    得分
  results.evaluation_result
    object    融合评测结果
  results.evaluation_result.average_speed
    number    平均速度
  results.evaluation_result.distance
    number    里程
  results.evaluation_result.metrics
    array    评测指标
  results.evaluation_result.metrics.importance
    string    评测指标重要度
  results.evaluation_result.metrics.module
    string    评测算法模块
  results.evaluation_result.metrics.name
    string    评测指标名称
  results.evaluation_result.metrics.performance
    string    评测性能类别
  results.evaluation_result.metrics.source
    string    评测指标来源
  results.evaluation_result.metrics.status
    string    评测结果状态
  results.evaluation_result.reach_time
    number    到达时间
  results.evaluation_result.score
    number    得分
  results.files_path_info
    object    仿真结果文件信息
  results.files_path_info.algorithm_log_path
    string    算法日志路径
  results.files_path_info.algorithm_meta_path
    string    算法pb文件元数据路径
  results.files_path_info.algorithm_pb_path
    string    算法pb文件路径
  results.files_path_info.evaluation_log_path
    string    评测日志路径
  results.files_path_info.evaluation_path
    string    评测osi文件路径
  results.files_path_info.osi_meta_path
    string    仿真pb文件元数据路径
  results.files_path_info.replay_path
    string    回放文件路径
  results.files_path_info.sim_osi_path
    string    仿真pb文件路径
  results.files_path_info.visualization_path
    string    评测可视化pb文件路径
  results.id
    integer    -
  results.labels
    array    场景资源标签
  results.passing_score
    integer    融合评测通过分数
  results.record_mode
    integer    录制模式
  results.scenario_id
    integer    场景id
  results.scenario_type
    integer    场景类型
  results.simulator_name
    string    仿真器名称
  results.started_at
    number    子任务开始时间
  results.status
    object    子任务状态
    
    * `0` - Success  成功
    * `1` - Pending  等待中
    * `2` - Scheduling  调度
    * `3` - Running  运行
    * `4` - Canceled  取消
    * `10` - Prepare Fail  准备失败
    * `11` - Controller Fail  控制失败
    * `12` - License Fail  许可失败
    * `13` - Simulator Fail  仿真器失败
    * `14` - Algorithm Fail  算法失败
    * `15` - Evaluation Fail  评测失败
    * `16` - Evicted  丢失
    * `31` - Timeout  超时
    * `32` - Unknown  未知
  results.updated_at
    number    -
  results.url
    string    -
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
      "algorithm_image_version": "string",
      "algorithm_name": "string",
      "batch": "string",
      "batch_name": "string",
      "created_at": 0,
      "custom_evaluation_image": "string",
      "datahub": true,
      "ended_at": 0,
      "evaluation": {
        "avgSpeed": 0,
        "distance": 0,
        "metrics": [
          {
            "displayName": "string",
            "importance": "string",
            "module": "string",
            "performance": "string",
            "source": "string",
            "status": "string",
            "type": "string"
          }
        ],
        "reachTime": 0,
        "score": 0
      },
      "evaluation_result": {
        "average_speed": 0,
        "distance": 0,
        "metrics": [
          {
            "importance": "string",
            "module": "string",
            "name": "string",
            "performance": "string",
            "source": "string",
            "status": "string"
          }
        ],
        "reach_time": 0,
        "score": 0
      },
      "files_path_info": {
        "algorithm_log_path": "string",
        "algorithm_meta_path": "string",
        "algorithm_pb_path": "string",
        "evaluation_log_path": "string",
        "evaluation_path": "string",
        "osi_meta_path": "string",
        "replay_path": "string",
        "sim_osi_path": "string",
        "visualization_path": "string"
      },
      "id": 0,
      "labels": [
        "string"
      ],
      "passing_score": 0,
      "record_mode": 0,
      "scenario_id": 0,
      "scenario_type": 0,
      "simulator_name": "string",
      "started_at": 0,
      "status": {},
      "updated_at": 0,
      "url": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
