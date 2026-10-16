# ListOpsModelTuningTasks

本接口用于查询当前租户下的模型优化任务列表，支持通过任务名称和任务状态进行过滤，并支持分页功能。同时，响应中会返回全局状态的分组统计信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/model-tuning-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --name
    optional    string    query    **参数解释：**
    任务名称，用于根据名称关键词筛选任务。
    
    **约束限制：**
    支持包含匹配的模糊搜索。
    
    **取值范围：**
    长度0-64个字符。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    任务状态，用于根据状态筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    draft草稿态，training训练中，stopped已停止，success成功，fail失败。
    
    **默认取值：**
    无
  --tag_key_exists
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签名称的资源。
    **约束限制**:
    支持批量查询多个标签名，最多支持10个标签。
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_key_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释**:
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的交集 
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的并集
    **约束限制**:
    不涉及。
    **取值范围**：
    长度为1-3个字符。允许的值为：
    - ALL
    - ANY
    **默认取值**:
    ALL
  --tag_value_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsModelTuningTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsModelTuningTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tag_key_exists": [
      "value1"
    ],
    "tag_key_matches": [
      "value1"
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      "value1"
    ]
  }
}
```

```bash
hcloud AgentArts ListOpsModelTuningTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足过滤条件的记录总数，用于计算分页总页数。
    
    **取值范围：**
    0-100的整数。
  status_count.draft
    integer    **参数解释：**
    草稿任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.training
    integer    **参数解释：**
    训练中任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopping
    integer    **参数解释：**
    停止中任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopped
    integer    **参数解释：**
    已停止任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.success
    integer    **参数解释：**
    成功任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.fail
    integer    **参数解释：**
    失败任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.deleting
    integer    **参数解释：**
    删除中任务个数。
    
    **取值范围：**
    0-1000的整数。
  tasks.[N].id
    string    **参数解释：**
    模型优化任务ID。
    
    **取值范围：**
    UUID格式字符串。
  tasks.[N].name
    string    **参数解释：**
    任务名称。
    
    **取值范围：**
    长度1-64个字符的字符串。
  tasks.[N].description
    string    **参数解释：**
    任务描述。
    
    **取值范围：**
    长度0-255个字符的字符串。
  tasks.[N].agent.type
    string    **参数解释：**
    智能体类型，区分优化目标是单智能体还是工作流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    单智能体agent，工作流workflow。
    
    **默认取值：**
    无
  tasks.[N].agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  tasks.[N].agent.version
    string    **参数解释：**
    智能体版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    版本号字符串。
    
    **默认取值：**
    latest
  tasks.[N].agent.node_type
    string    **参数解释：**
    工作流节点类型，仅当type为workflow时有效，指定优化工作流中的哪类节点。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    意图识别intent_detection，大模型llm。
    
    **默认取值：**
    无
  tasks.[N].agent.node_id
    string    **参数解释：**
    工作流节点ID，对应工作流中特定节点的唯一标识。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的工作流需要是“已提交”状态。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    有效节点标识符字符串。
    
    **默认取值：**
    无
  tasks.[N].model_name
    string    **参数解释：**
    调优模型名称。
    
    **取值范围：**
    qwen3_8b或qwen3_1_7b。
  tasks.[N].train_agent.id
    string    **参数解释：**
    智能体ID，训练实例关联的智能体。
    
    **取值范围：**
    有效标识符字符串。
  tasks.[N].train_agent.version
    string    **参数解释：**
    智能体版本。
    
    **取值范围：**
    版本号字符串。
  tasks.[N].train_agent.model_provider_id
    string    **参数解释：**
    训练模型的供应商ID，标识模型来源的服务商。
    
    **取值范围：**
    供应商标识字符串。
  tasks.[N].train_agent.model_id
    string    **参数解释：**
    训练模型ID，标识正在被训练的具体模型实例。
    
    **取值范围：**
    模型标识字符串。
  tasks.[N].training_type
    string    **参数解释：**
    训练类型。
    
    **取值范围：**
    固定值为rl（强化学习）。
  tasks.[N].tuning_method
    string    **参数解释：**
    调优方法。
    
    **取值范围：**
    固定值为grpo（群组相对策略优化）。
  tasks.[N].reward_setting.reward_type
    string    **参数解释：**
    奖励类型，决定采用何种方式评估模型输出质量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    rule：规则奖励，基于预定义规则进行评分；generative：生成式奖励，使用判别模型进行评分；code：基于代码进行评分。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.model_name
    string    **参数解释：**
    模型名称，用于生成式奖励打分的裁判模型。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    支持的判别模型名称字符串。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.apikey_credential_provider
    string    **参数解释：**
    API密钥凭证提供者，用于访问判别模型的认证信息。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    平台中配置的凭证名称。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.rubric
    string    **参数解释：**
    评分标准，指导判别模型进行评分的提示词内容。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    长度0-4096个字符的提示词。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.rules.[N].function_name
    string    **参数解释：**
    规则名称，对应具体的奖励计算逻辑。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    思维链式奖励think_format_reward，精准匹配奖励exact_match_reward，数值匹配奖励math_correctness_reward。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.rules.[N].weight
    number    **参数解释：**
    权重，表示该规则在总奖励中的占比。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    0.0到1.0之间的浮点数。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.rules.[N].regex
    string    **参数解释：**
    正则表达式，用于匹配模型输出的特定格式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    合法的正则表达式字符串。
    
    **默认取值：**
    无
  tasks.[N].reward_setting.code_interpreter_id
    string    **参数解释：**
    代码解释器ID，可通过[查询代码解释器列表](https://support.huaweicloud.com/api-agentarts/ListCoreCodeInterpreters.html)接口获取。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    符合UUID正则^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
    
    **默认取值：**
    不涉及。
  tasks.[N].reward_setting.code
    string    **参数解释：**
    计算奖励的代码片段。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    最大长度4000。
    
    **默认取值：**
    不涉及。
  tasks.[N].parameter_setting.actor_optimizer_lr
    string    **参数解释：**
    优化器学习率，控制模型参数更新的步长。
    
    **约束限制：**
    数值过大可能导致训练震荡，过小可能导致收敛缓慢。
    
    **取值范围：**
    科学计数法字符串，如1.0E-5。
    
    **默认取值：**
    无
  tasks.[N].parameter_setting.train_batch_size
    integer    **参数解释：**
    批大小，单次训练迭代中使用的样本数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个样本。
    
    **默认取值：**
    无
  tasks.[N].parameter_setting.rollout_num
    integer    **参数解释：**
    分组大小，GRPO算法中每次生成用于对比的样本组数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个分组。
    
    **默认取值：**
    无
  tasks.[N].parameter_setting.epoch_num
    integer    **参数解释：**
    训练轮数，全量数据集被模型训练的次数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    取值范围：1到1000的正整数，单位为轮。
    
    **默认取值：**
    无
  tasks.[N].parameter_setting.max_length
    integer    **参数解释：**
    最大长度，模型生成序列的最大Token数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到100000的正整数，单位为个Token。
    
    **默认取值：**
    无
  tasks.[N].parameter_setting.ckpt_save_step
    integer    **参数解释：**
    保存频率，每隔多少个训练步保存一次模型检查点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到10000的正整数，单位为步。
    
    **默认取值：**
    无
  tasks.[N].dataset.id
    string    **参数解释：**
    数据集ID，标识已创建的训练数据集。
    
    **取值范围：**
    真实存在的数据集ID字符串。
  tasks.[N].dataset.version
    string    **参数解释：**
    数据集版本号。
    
    **取值范围：**
    版本号字符串。
  tasks.[N].dataset.version_name
    string    **参数解释：**
    版本显示名称。
    
    **取值范围：**
    版本显示名称字符串。
  tasks.[N].validation_set.id
    string    **参数解释：**
    数据集ID，标识已创建的训练数据集。
    
    **取值范围：**
    真实存在的数据集ID字符串。
  tasks.[N].validation_set.version
    string    **参数解释：**
    数据集版本号。
    
    **取值范围：**
    版本号字符串。
  tasks.[N].validation_set.version_name
    string    **参数解释：**
    版本显示名称。
    
    **取值范围：**
    版本显示名称字符串。
  tasks.[N].validation_set_ratio
    integer    **参数解释：**
    验证集比例。
    
    **取值范围：**
    0到99的整数（单位：%）
  tasks.[N].train_product_path
    string    **参数解释：**
    训练产物路径。
    
    **取值范围：**
    不涉及
  tasks.[N].log_config.enabled
    boolean    **参数解释：**
    是否开启日志采集。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    true或false。
    
    **默认取值：**
    false
  tasks.[N].log_config.project_id
    string    **参数解释：**
    项目ID。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  tasks.[N].log_config.storage_mode
    string    **参数解释：**
    日志存储方式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    prefabricate：预制，customize：自定义。
    
    **默认取值：**
    无
  tasks.[N].log_config.group_id
    string    **参数解释：**
    日志组ID，可以通过LTS的控制台页面或者LTS日志组查询接口获取。日志组ID和日志流ID都没有指定时，使用默认的日志组和日志流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  tasks.[N].log_config.stream_id
    string    **参数解释：**
    日志流ID，可以通过LTS的控制台页面或者LTS日志流查询接口获取。
    
    **约束限制：**
    日志组ID指定时，日志流ID必填。
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  tasks.[N].agency_name
    string    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **取值范围：**
    有效的IAM委托名称字符串。
  tasks.[N].status
    string    **参数解释：**
    任务状态。
    
    **取值范围：**
    draft草稿态，training训练中，stopped已停止，success成功，fail失败，deleting删除中，stopping停止中。
  tasks.[N].fail_detail.error_code
    string    **参数解释：**
    错误码。
    
    **取值范围：**
    规范化的系统错误码字符串。
  tasks.[N].fail_detail.error_msg
    string    **参数解释：**
    错误信息。
    
    **取值范围：**
    错误描述字符串。
  tasks.[N].progress
    number    **参数解释：**
    任务进度，单位：%。
    
    **取值范围：**
    0.0到100.0之间的浮点数。
  tasks.[N].created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].updated_at
    integer    **参数解释：**
    更新时间（单位：毫秒）
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].executed_at
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].end_at
    integer    **参数解释：**
    执行结束时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].executed_time
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    大于等于0的整数（单位：分钟）
  tasks.[N].tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tasks.[N].tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status_count": {
    "deleting": 930,
    "draft": 602,
    "fail": 706,
    "stopped": 563,
    "stopping": 596,
    "success": 230,
    "training": 146
  },
  "tasks": [
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "dataset": {
        "id": 123456,
        "version": "1.0.1"
      },
      "description": "测试任务。",
      "id": "xxx",
      "model_name": "qwen3_8b",
      "name": "evol-task",
      "parameter_setting": {
        "actor_optimizer_lr": 0.00001,
        "epoch_num": 10,
        "rollout_num": 5,
        "train_batch_size": 5
      },
      "reward_setting": {
        "model_name": "Qwen3-8B",
        "reward_type": "generative",
        "rubric": "你是一个评分大模型xxxx"
      },
      "train_product_path": "obs://train/output",
      "training_type": "rl",
      "tuning_method": "grpo"
    },
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "dataset": {
        "id": 123456,
        "version": "1.0.1"
      },
      "description": "测试任务。",
      "id": "xxx",
      "model_name": "qwen3_8b",
      "name": "evol-task",
      "parameter_setting": {
        "actor_optimizer_lr": 0.00001,
        "epoch_num": 10,
        "rollout_num": 5,
        "train_batch_size": 5
      },
      "reward_setting": {
        "model_name": "Qwen3-8B",
        "reward_type": "generative",
        "rubric": "你是一个评分大模型xxxx"
      },
      "train_product_path": "obs://train/output",
      "training_type": "rl",
      "tuning_method": "grpo"
    },
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "dataset": {
        "id": 123456,
        "version": "1.0.1"
      },
      "description": "测试任务。",
      "id": "xxx",
      "model_name": "qwen3_8b",
      "name": "evol-task",
      "parameter_setting": {
        "actor_optimizer_lr": 0.00001,
        "epoch_num": 10,
        "rollout_num": 5,
        "train_batch_size": 5
      },
      "reward_setting": {
        "model_name": "Qwen3-8B",
        "reward_type": "generative",
        "rubric": "你是一个评分大模型xxxx"
      },
      "train_product_path": "obs://train/output",
      "training_type": "rl",
      "tuning_method": "grpo"
    },
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "dataset": {
        "id": 123456,
        "version": "1.0.1"
      },
      "description": "测试任务。",
      "id": "xxx",
      "model_name": "qwen3_8b",
      "name": "evol-task",
      "parameter_setting": {
        "actor_optimizer_lr": 0.00001,
        "epoch_num": 10,
        "rollout_num": 5,
        "train_batch_size": 5
      },
      "reward_setting": {
        "model_name": "Qwen3-8B",
        "reward_type": "generative",
        "rubric": "你是一个评分大模型xxxx"
      },
      "train_product_path": "obs://train/output",
      "training_type": "rl",
      "tuning_method": "grpo"
    },
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "dataset": {
        "id": 123456,
        "version": "1.0.1"
      },
      "description": "测试任务。",
      "id": "xxx",
      "model_name": "qwen3_8b",
      "name": "evol-task",
      "parameter_setting": {
        "actor_optimizer_lr": 0.00001,
        "epoch_num": 10,
        "rollout_num": 5,
        "train_batch_size": 5
      },
      "reward_setting": {
        "model_name": "Qwen3-8B",
        "reward_type": "generative",
        "rubric": "你是一个评分大模型xxxx"
      },
      "train_product_path": "obs://train/output",
      "training_type": "rl",
      "tuning_method": "grpo"
    }
  ],
  "total": 8
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
