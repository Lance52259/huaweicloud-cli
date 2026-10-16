# ShowOpsSynthesisTask

该接口用于通过任务ID检索特定评测集合成任务的完整信息，涵盖任务配置快照、实时执行状态及生成统计。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets-synthesis/{{synthesis_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --synthesis_id
    required    string    path    **参数解释：**
    合成任务的唯一标识符（ID），该参数用于在路径中指定特定的合成任务，以便执行查询、停止或删除等操作。
    **约束限制：**
    字符串长度限制为1到64个字符。通常采用标准 UUID格式。
    **取值范围：**
    1-64位字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsSynthesisTask --cli-profile=profileName --synthesis_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    合成任务的唯一标识符。
  name
    string    **参数解释：**
    用户为合成任务定义的描述性名称。
  scenario_type
    string    **参数解释：**
    合成任务所属的技术场景分类标识。
  scenario_name
    string    **参数解释：**
    合成场景的友好展示名称。
  scenario_description
    string    **参数解释：**
    该合成任务具体业务逻辑或目标的详细说明。
  status
    string    **参数解释：**
    合成任务当前的生命周期运行状态。
    **取值范围：**
    字符长度1-100，pending(等待执行)，running(正在运行)，completed(已完成)，failed(执行失败)，stopped(已人工停止)。
  stats.total
    integer    **参数解释：**  
    任务计划生成的总样本条数。
    **取值范围：**  
    0-500。
  stats.progress
    integer    **参数解释：**  
    当前任务执行的百分比进度。
    **取值范围：**  
    0-100。
  stats.success
    integer    **参数解释：**  
    当前已成功生成的样本总数。
    **取值范围：**  
    0-500。
  stats.failed
    integer    **参数解释：**  
    在合成过程中失败的样本总数。
    **取值范围：**  
    0-500。
  stats.running
    integer    **参数解释：**  
    当前正处于活跃生成阶段的样本条数。
    **取值范围：**  
    0-500。
  stats.pending
    integer    **参数解释：**  
    尚未开始执行、在队列中等待的样本条数。
    **取值范围：**  
    0-500。
  usage.prompt_tokens
    integer    **参数解释：**  
    输入提示词所消耗的Token数量。
    **取值范围：**  
    0-9,999,999,999。
  usage.completion_tokens
    integer    **参数解释：**  
    模型生成内容所消耗的Token数量。
    **取值范围：**  
    0-9,999,999,999。
  usage.total_tokens
    integer    **参数解释：**  
    本次任务产生的Token消耗总量。
    **取值范围：**  
    0-9,999,999,999。
  model_config.model_id
    string    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  model_config.model_name
    string    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  model_config.temperature
    number    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  model_config.max_tokens
    integer    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  model_config.top_p
    number    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  model_config.frequency_penalty
    number    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  seed_data.type
    string    **参数解释：**  
    种子数据的来源类型。
    **取值范围：**  
    dataset(评测集)，file(文件)。
  seed_data.dataset_id
    string    **参数解释：**  
    种子评测集的唯一ID。
    **取值范围：**  
    符合通用唯一识别码(UUID)标准的字符串。
  seed_data.dataset_name
    string    **参数解释：**  
    种子评测集的展示名称。
    **取值范围：**  
    任意字符串。
  seed_data.dataset_version_id
    string    **参数解释：**  
    种子评测集版本的内部唯一标识符。
    **取值范围：**  
    符合通用唯一识别码(UUID)标准的字符串。
  seed_data.dataset_version
    string    **参数解释：**  
    种子评测集的可读版本号。
    **取值范围：**  
    如0.0.1。
  seed_data.file_name
    string    **参数解释：**  
    作为种子源的临时文件名称。
    **取值范围：**  
    文件名。
  seed_data.obs_tmp_file_id
    string    **参数解释：**  
    种子数据文件在对象存储中的路径。
    **取值范围：**  
    OBS路径。
  schemas.[N].name
    string    **参数解释：**  
    合成字段的名称。
    **取值范围：**  
    长度1-100字符，由字母、数字、下划线组成。
  schemas.[N].description
    string    **参数解释：**  
    合成字段的业务含义描述。
    **取值范围：**  
    任意字符串。
  schemas.[N].synthesis_requirement
    string    **参数解释：**  
    合成要求，用于指导LLM生成该字段的思考路径。
    **取值范围：**  
    0-4000字符，详细的指令说明。
  base_info.created_at
    string    **参数解释：**
    任务在系统中创建的时间戳。
    **取值范围：**
    日期时间字符串。
  base_info.start_at
    string    **参数解释：**
    任务正式开始执行的精确时刻。
    **取值范围：**
    日期时间字符串。
  base_info.updated_at
    string    **参数解释：**
    任务状态或元数据最后一次变更的时间。
    **取值范围：**
    日期时间字符串。
  base_info.completed_at
    string    **参数解释：**
    任务执行完毕（无论成败）的时间。
    **取值范围：**
    日期时间字符串。
  base_info.duration_seconds
    integer    **参数解释：**
    任务的有效运行总时长（秒）。
    **取值范围：**
    非负整数。
  base_info.created_by.name
    string    **参数解释：**
    用户的显示名称。
    **取值范围：**
    任意字符串。
  base_info.created_by.user_id
    string    **参数解释：**
    用户在账号系统中的唯一身份ID。
    **取值范围：**
    不涉及
  base_info.started_by.name
    string    **参数解释：**
    用户的显示名称。
    **取值范围：**
    任意字符串。
  base_info.started_by.user_id
    string    **参数解释：**
    用户在账号系统中的唯一身份ID。
    **取值范围：**
    不涉及
  error_message
    string    **参数解释：**
    任务失败时的错误信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  is_free
    boolean    **参数解释：**
    是否使用免费额度创建的任务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：免费任务
    - false：付费任务
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "task_uuid",
  "stats": {
    "total": 50
  },
  "status": "running"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
