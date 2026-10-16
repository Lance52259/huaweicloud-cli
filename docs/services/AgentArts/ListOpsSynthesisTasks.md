# ListOpsSynthesisTasks

该接口用于分页查询当前租户下所有已提交的评测集合成异步任务，支持按任务名称、状态等多种过滤条件进行检索，提供任务执行进度。
适用场景：
- 任务进度查看：在发起大规模数据合成后，通过此接口批量获取任务的运行状态（如：进行中、已完成、已失败）。
- 历史合成记录管理：复盘并管理过往提交的数据生成任务，审计合成任务的执行频率与成功率。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets-synthesis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    必须为整数，且大小在1到100之间。
    **取值范围：**
    1-100。
    **默认取值：**
    10。
  --name
    optional    string    query    **参数解释：**
    任务名称检索字段。支持根据创建任务时自定义的名称进行筛选。
    **约束限制：**
    支持模糊匹配，字符串长度限制为0到100个字符。
    **取值范围：**
    0到100字符。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    必须为整数，且大小在0到10,000之间。
    **取值范围：**
    0-10000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    任务状态过滤条件。用于筛选处于特定生命周期阶段的合成任务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `pending`: 等待中
    - `running`: 运行中
    - `completed`: 已完成
    - `failed`: 失败
    - `stopped`: 已停止
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsSynthesisTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsSynthesisTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsSynthesisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  syntheses.[N].id
    string    **参数解释：**  
    合成任务的唯一标识符。
    **约束限制：**  
    1-64 字符。
    **取值范围：**  
    UUID或系统生成的ID。
    **默认取值：**  
    不涉及。
  syntheses.[N].name
    string    **参数解释：**  
    用户为合成任务定义的名称。
    **约束限制：**  
    1-100字符。
    **取值范围：**  
    任意字符串。
    **默认取值：**  
    不涉及。
  syntheses.[N].scenario_type
    string    **参数解释：**  
    合成任务的技术场景类型。
    **约束限制：**  
    枚举值。
    **取值范围：**  
    seed_data等。
    **默认取值：**  
    不涉及。
  syntheses.[N].scenario_name
    string    **参数解释：**  
    场景的友好展示名称。
    **约束限制：**  
    1-4000字符。
    **取值范围：**  
    如 "基于种子数据泛化"。
    **默认取值：**  
    不涉及。
  syntheses.[N].scenario_description
    string    **参数解释：**  
    合成任务背景的详细描述。
    **约束限制：**  
    1-4000字符。
    **取值范围：**  
    场景背景文本。
    **默认取值：**  
    不涉及。
  syntheses.[N].stats
    object    **参数解释：**  
    合成任务的运行状态统计列表。
    **约束限制：**  
    数组类型。
    **取值范围：**  
    不涉及。
    **默认取值：**  
    不涉及。
  syntheses.[N].status
    string    **参数解释：**  
    合成任务当前的生命周期状态。
    **约束限制：**  
    枚举类型。
    **取值范围：**  
    pending, running, completed, failed, stopped。
    **默认取值：**  
    pending。
  syntheses.[N].error_message
    string    **参数解释：**  
    任务失败时的错误信息。
    **约束限制：**  
    不涉及。
    **取值范围：**  
    不涉及。
    **默认取值：**  
    不涉及。
  syntheses.[N].is_free
    boolean    **参数解释：**  
    是否使用免费额度创建的任务。
    **约束限制：**  
    不涉及。
    **取值范围：**  
    - true：免费任务
    - false：付费任务
    **默认取值：**  
    不涉及。
  syntheses.[N].model_config.model_id
    string    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  syntheses.[N].model_config.model_name
    string    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  syntheses.[N].model_config.temperature
    number    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  syntheses.[N].model_config.max_tokens
    integer    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  syntheses.[N].model_config.top_p
    number    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  syntheses.[N].model_config.frequency_penalty
    number    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  syntheses.[N].seed_data.type
    string    **参数解释：**  
    种子数据的来源类型。
    **取值范围：**  
    dataset(评测集)，file(文件)。
  syntheses.[N].seed_data.dataset_id
    string    **参数解释：**  
    种子评测集的唯一ID。
    **取值范围：**  
    符合通用唯一识别码(UUID)标准的字符串。
  syntheses.[N].seed_data.dataset_name
    string    **参数解释：**  
    种子评测集的展示名称。
    **取值范围：**  
    任意字符串。
  syntheses.[N].seed_data.dataset_version_id
    string    **参数解释：**  
    种子评测集版本的内部唯一标识符。
    **取值范围：**  
    符合通用唯一识别码(UUID)标准的字符串。
  syntheses.[N].seed_data.dataset_version
    string    **参数解释：**  
    种子评测集的可读版本号。
    **取值范围：**  
    如0.0.1。
  syntheses.[N].seed_data.file_name
    string    **参数解释：**  
    作为种子源的临时文件名称。
    **取值范围：**  
    文件名。
  syntheses.[N].seed_data.obs_tmp_file_id
    string    **参数解释：**  
    种子数据文件在对象存储中的路径。
    **取值范围：**  
    OBS路径。
  syntheses.[N].base_info.created_at
    string    **参数解释：**
    任务在系统中创建的时间戳。
    **取值范围：**
    日期时间字符串。
  syntheses.[N].base_info.start_at
    string    **参数解释：**
    任务正式开始执行的精确时刻。
    **取值范围：**
    日期时间字符串。
  syntheses.[N].base_info.updated_at
    string    **参数解释：**
    任务状态或元数据最后一次变更的时间。
    **取值范围：**
    日期时间字符串。
  syntheses.[N].base_info.completed_at
    string    **参数解释：**
    任务执行完毕（无论成败）的时间。
    **取值范围：**
    日期时间字符串。
  syntheses.[N].base_info.duration_seconds
    integer    **参数解释：**
    任务的有效运行总时长（秒）。
    **取值范围：**
    非负整数。
  syntheses.[N].base_info.created_by.name
    string    **参数解释：**
    用户的显示名称。
    **取值范围：**
    任意字符串。
  syntheses.[N].base_info.created_by.user_id
    string    **参数解释：**
    用户在账号系统中的唯一身份ID。
    **取值范围：**
    不涉及
  syntheses.[N].base_info.started_by.name
    string    **参数解释：**
    用户的显示名称。
    **取值范围：**
    任意字符串。
  syntheses.[N].base_info.started_by.user_id
    string    **参数解释：**
    用户在账号系统中的唯一身份ID。
    **取值范围：**
    不涉及
  total
    integer    **参数解释：**  
    符合当前筛选条件的任务总记录数。
    **取值范围：**  
    0-500。
  total_task_status.success
    integer    成功任务数
  total_task_status.partial_success
    integer    部分成功任务数
  total_task_status.running
    integer    运行中任务数
  total_task_status.pending
    integer    待执行任务数
  total_task_status.failed
    integer    失败任务数
  total_task_status.stopped
    integer    已停止任务数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "syntheses": [
    {
      "base_info": {
        "completed_at": "2026-02-27T03:09:53.799Z",
        "created_at": "2026-02-27T03:09:53.799Z",
        "created_by": {
          "name": "op_svc_modelartsversatile_container0",
          "user_id": "6f80301edacc43728bf47b6a6484d512"
        },
        "duration_seconds": 325,
        "start_at": "2026-02-27T03:09:53.799Z",
        "started_by": {
          "name": "op_svc_modelartsversatile_container0",
          "user_id": "6f80301edacc43728bf47b6a6484d512"
        },
        "updated_at": "2026-02-27T03:09:53.799Z"
      },
      "generated_count": 33,
      "id": "task_uuid",
      "model_config": {
        "frequency_penalty": 0,
        "max_tokens": 4096,
        "model_id": "1749615103",
        "model_name": "豆包·1.6·自动深度思考",
        "temperature": 0.1,
        "top_p": 0.7
      },
      "name": "task_uuid",
      "progress": 65,
      "sample_count": 50,
      "scenario_description": "基于现有100条React问答，生成50条更复杂的面试题",
      "scenario_name": "基于种子数据泛化",
      "scenario_type": "seed_data",
      "seed_data": {
        "dataset_id": "c3c2571d-a8b0-4447-8b79-a67cac076768",
        "dataset_name": "种子评测集名称",
        "dataset_version": "0.0.1",
        "dataset_version_id": "c3c2571d-a8b0-4447-8b79-a67cac076768",
        "file_name": "seed.jsonl",
        "obs_tmp_file_id": "obs:../path/to/seed.jsonl",
        "type": "dataset"
      },
      "status": "running"
    }
  ],
  "total": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
