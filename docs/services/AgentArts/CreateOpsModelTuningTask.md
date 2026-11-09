# CreateOpsModelTuningTask

本接口用于创建一个全新的模型优化任务。并配置训练任务中所使用的大模型、数据集与超参配置。
智能体优化的目的是对智能体或工作流中的大模型进行端到端的定向调优，通过强化学习算法提升模型在特定业务场景下的推理与表达能力。任务创建后默认进入“草稿”状态。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/model-tuning-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_name
    required    string    body    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **约束限制：**
    必须是IAM中已创建的有效委托。
    
    **取值范围：**
    合法的委托名称字符串。
    
    **默认取值：**
    无
  --agent.id
    required    string    body    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  --agent.type
    required    string    body    **参数解释：**
    智能体类型，区分优化目标是单智能体还是工作流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    单智能体agent，工作流workflow。
    
    **默认取值：**
    无
  --dataset.id
    required    string    body    **参数解释：**
    数据集ID，标识已创建的训练数据集。可通过获取评测集列表接口查询，注意需要使用latest_version不为空的数据集，不为空即表示该数据集已经执行过发布。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集ID，可通过[查询数据集列表](https://support.huaweicloud.com/api-agentarts/ListOpsDatasets.html)接口获取。
    
    **默认取值：**
    无
  --dataset.version
    required    string    body    **参数解释：**
    数据集版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集版本号字符串。
    
    **默认取值：**
    无
  --model_name
    required    string    body    **参数解释：**
    基础调优模型名称，作为本次优化训练的底座模型。
    
    **约束限制：** 
    必须是系统支持的基础模型。
    
    **取值范围：** 
    可选值为 qwen3_8b 或 qwen3_1_7b。
    
    **默认取值： **
    无
  --name
    required    string    body    **参数解释：**
    任务名称，用于标识和区分不同的模型优化任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度1-64个字符，支持中文、字母、数字、中划线及下划线。
    
    **默认取值：**
    无
  --parameter_setting.actor_optimizer_lr
    required    string    body    **参数解释：**
    优化器学习率，控制模型参数更新的步长。
    
    **约束限制：**
    数值过大可能导致训练震荡，过小可能导致收敛缓慢。
    
    **取值范围：**
    科学计数法字符串，如1.0E-5。
    
    **默认取值：**
    无
  --parameter_setting.ckpt_save_step
    required    integer    body    **参数解释：**
    保存频率，每隔多少个训练步保存一次模型检查点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到10000的正整数，单位为步。
    
    **默认取值：**
    无
  --parameter_setting.epoch_num
    required    integer    body    **参数解释：**
    训练轮数，全量数据集被模型训练的次数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    取值范围：1到1000的正整数，单位为轮。
    
    **默认取值：**
    无
  --parameter_setting.max_length
    required    integer    body    **参数解释：**
    最大长度，模型生成序列的最大Token数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到100000的正整数，单位为个Token。
    
    **默认取值：**
    无
  --parameter_setting.rollout_num
    required    integer    body    **参数解释：**
    分组大小，GRPO算法中每次生成用于对比的样本组数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个分组。
    
    **默认取值：**
    无
  --parameter_setting.train_batch_size
    required    integer    body    **参数解释：**
    批大小，单次训练迭代中使用的样本数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个样本。
    
    **默认取值：**
    无
  --reward_setting.reward_type
    required    string    body    **参数解释：**
    奖励类型，决定采用何种方式评估模型输出质量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    rule：规则奖励，基于预定义规则进行评分；generative：生成式奖励，使用判别模型进行评分；code：基于代码进行评分。
    
    **默认取值：**
    无
  --train_product_path
    required    string    body    **参数解释：**
    训练产物OBS路径。
    
    **约束限制：**
    必须是真实存在的OBS路径且具备读写权限。
    
    **取值范围：**
    不涉及
    
    **默认取值：**
    无
  --agent.node_id
    optional    string    body    **参数解释：**
    工作流节点ID，对应工作流中特定节点的唯一标识。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的工作流需要是“已提交”状态。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    有效节点标识符字符串。
    
    **默认取值：**
    无
  --agent.node_type
    optional    string    body    **参数解释：**
    工作流节点类型，仅当type为workflow时有效，指定优化工作流中的哪类节点。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    意图识别intent_detection，大模型llm。
    
    **默认取值：**
    无
  --agent.version
    optional    string    body    **参数解释：**
    智能体版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    版本号字符串。
    
    **默认取值：**
    latest
  --description
    optional    string    body    **参数解释：**
    任务的详细描述，用于记录任务目的或备注信息。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度0-1024个字符。
    
    **默认取值：**
    无
  --log_config.enabled
    optional    boolean    body    **参数解释：**
    是否开启日志采集。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    true或false。
    
    **默认取值：**
    false
  --log_config.group_id
    optional    string    body    **参数解释：**
    日志组ID，可以通过LTS的控制台页面或者LTS日志组查询接口获取。日志组ID和日志流ID都没有指定时，使用默认的日志组和日志流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  --log_config.storage_mode
    optional    string    body    **参数解释：**
    日志存储方式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    prefabricate：预制，customize：自定义。
    
    **默认取值：**
    无
  --log_config.stream_id
    optional    string    body    **参数解释：**
    日志流ID，可以通过LTS的控制台页面或者LTS日志流查询接口获取。
    
    **约束限制：**
    日志组ID指定时，日志流ID必填。
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  --reward_setting.apikey_credential_provider
    optional    string    body    **参数解释：**
    API密钥凭证提供者，用于访问判别模型的认证信息。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    平台中配置的凭证名称。
    
    **默认取值：**
    无
  --reward_setting.code
    optional    string    body    **参数解释：**
    计算奖励的代码片段。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    最大长度4000。
    
    **默认取值：**
    不涉及。
  --reward_setting.code_interpreter_id
    optional    string    body    **参数解释：**
    代码解释器ID，可通过[查询代码解释器列表](https://support.huaweicloud.com/api-agentarts/ListCoreCodeInterpreters.html)接口获取。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    符合UUID正则^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
    
    **默认取值：**
    不涉及。
  --reward_setting.model_name
    optional    string    body    **参数解释：**
    模型名称，用于生成式奖励打分的裁判模型。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    支持的判别模型名称字符串。
    
    **默认取值：**
    无
  --reward_setting.rubric
    optional    string    body    **参数解释：**
    评分标准，指导判别模型进行评分的提示词内容。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    长度0-4096个字符的提示词。
    
    **默认取值：**
    无
  --reward_setting.rules.[N].function_name
    optional    string    body    **参数解释：**
    规则名称，对应具体的奖励计算逻辑。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    思维链式奖励think_format_reward，精准匹配奖励exact_match_reward，数值匹配奖励math_correctness_reward。
    
    **默认取值：**
    无
  --reward_setting.rules.[N].regex
    optional    string    body    **参数解释：**
    正则表达式，用于匹配模型输出的特定格式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    合法的正则表达式字符串。
    
    **默认取值：**
    无
  --reward_setting.rules.[N].weight
    optional    number    body    **参数解释：**
    权重，表示该规则在总奖励中的占比。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    0.0到1.0之间的浮点数。
    
    **默认取值：**
    无
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  --training_type
    optional    string    body    **参数解释：**
    训练类型，决定模型训练所采用的学习算法类别。
    
    **约束限制：**
    目前仅支持强化学习。
    
    **取值范围：**
    固定值为rl。
    
    **默认取值：**
    rl
  --tuning_method
    optional    string    body    **参数解释：** 
    调优方法/算法，指定模型优化所使用的具体算法策略。
    
    **约束限制：** 
    目前仅支持群组相对优化算法。
    
    **取值范围：** 
    固定值为 grpo。
    
    **默认取值：** 
    grpo
  --validation_set.id
    optional    string    body    **参数解释：**
    数据集ID，标识已创建的训练数据集。可通过获取评测集列表接口查询，注意需要使用latest_version不为空的数据集，不为空即表示该数据集已经执行过发布。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集ID，可通过[查询数据集列表](https://support.huaweicloud.com/api-agentarts/ListOpsDatasets.html)接口获取。
    
    **默认取值：**
    无
  --validation_set.version
    optional    string    body    **参数解释：**
    数据集版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集版本号字符串。
    
    **默认取值：**
    无
  --validation_set_ratio
    optional    integer    body    **参数解释：**
    验证集比例，使用训练数据集中的部分数据进行验证。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    0到99的整数（单位：%）
    
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateOpsModelTuningTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsModelTuningTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "agent": {
      "id": "string",
      "node_id": "string",
      "node_type": "intent_detection",
      "type": "agent",
      "version": "string"
    },
    "dataset": {
      "id": "string",
      "version": "string"
    },
    "description": "string",
    "log_config": {
      "enabled": true,
      "group_id": "string",
      "storage_mode": "prefabricate",
      "stream_id": "string"
    },
    "model_name": "string",
    "name": "string",
    "parameter_setting": {
      "actor_optimizer_lr": "string",
      "ckpt_save_step": 0,
      "epoch_num": 0,
      "max_length": 0,
      "rollout_num": 0,
      "train_batch_size": 0
    },
    "reward_setting": {
      "apikey_credential_provider": "string",
      "code": "string",
      "code_interpreter_id": "string",
      "model_name": "string",
      "reward_type": "rule",
      "rubric": "string",
      "rules": [
        {
          "function_name": "think_format_reward",
          "regex": "string",
          "weight": 0
        }
      ]
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "train_product_path": "string",
    "training_type": "rl",
    "tuning_method": "grpo",
    "validation_set": {
      "id": "string",
      "version": "string"
    },
    "validation_set_ratio": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateOpsModelTuningTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    模型优化任务ID。
    
    **取值范围：**
    UUID格式字符串。
  name
    string    **参数解释：**
    任务名称。
    
    **取值范围：**
    长度1-64个字符的字符串。
  description
    string    **参数解释：**
    任务描述。
    
    **取值范围：**
    长度0-255个字符的字符串。
  agent.type
    string    **参数解释：**
    智能体类型，区分优化目标是单智能体还是工作流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    单智能体agent，工作流workflow。
    
    **默认取值：**
    无
  agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  agent.version
    string    **参数解释：**
    智能体版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    版本号字符串。
    
    **默认取值：**
    latest
  agent.node_type
    string    **参数解释：**
    工作流节点类型，仅当type为workflow时有效，指定优化工作流中的哪类节点。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    意图识别intent_detection，大模型llm。
    
    **默认取值：**
    无
  agent.node_id
    string    **参数解释：**
    工作流节点ID，对应工作流中特定节点的唯一标识。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的工作流需要是“已提交”状态。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    有效节点标识符字符串。
    
    **默认取值：**
    无
  model_name
    string    **参数解释：**
    调优模型名称。
    
    **取值范围：**
    qwen3_8b或qwen3_1_7b。
  train_agent.id
    string    **参数解释：**
    智能体ID，训练实例关联的智能体。
    
    **取值范围：**
    有效标识符字符串。
  train_agent.version
    string    **参数解释：**
    智能体版本。
    
    **取值范围：**
    版本号字符串。
  train_agent.model_provider_id
    string    **参数解释：**
    训练模型的供应商ID，标识模型来源的服务商。
    
    **取值范围：**
    供应商标识字符串。
  train_agent.model_id
    string    **参数解释：**
    训练模型ID，标识正在被训练的具体模型实例。
    
    **取值范围：**
    模型标识字符串。
  training_type
    string    **参数解释：**
    训练类型。
    
    **取值范围：**
    固定值为rl（强化学习）。
  tuning_method
    string    **参数解释：**
    调优方法。
    
    **取值范围：**
    固定值为grpo（群组相对策略优化）。
  reward_setting.reward_type
    string    **参数解释：**
    奖励类型，决定采用何种方式评估模型输出质量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    rule：规则奖励，基于预定义规则进行评分；generative：生成式奖励，使用判别模型进行评分；code：基于代码进行评分。
    
    **默认取值：**
    无
  reward_setting.model_name
    string    **参数解释：**
    模型名称，用于生成式奖励打分的裁判模型。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    支持的判别模型名称字符串。
    
    **默认取值：**
    无
  reward_setting.apikey_credential_provider
    string    **参数解释：**
    API密钥凭证提供者，用于访问判别模型的认证信息。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    平台中配置的凭证名称。
    
    **默认取值：**
    无
  reward_setting.rubric
    string    **参数解释：**
    评分标准，指导判别模型进行评分的提示词内容。
    
    **约束限制：**
    generative类型必填。
    
    **取值范围：**
    长度0-4096个字符的提示词。
    
    **默认取值：**
    无
  reward_setting.rules.[N].function_name
    string    **参数解释：**
    规则名称，对应具体的奖励计算逻辑。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    思维链式奖励think_format_reward，精准匹配奖励exact_match_reward，数值匹配奖励math_correctness_reward。
    
    **默认取值：**
    无
  reward_setting.rules.[N].weight
    number    **参数解释：**
    权重，表示该规则在总奖励中的占比。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    0.0到1.0之间的浮点数。
    
    **默认取值：**
    无
  reward_setting.rules.[N].regex
    string    **参数解释：**
    正则表达式，用于匹配模型输出的特定格式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    合法的正则表达式字符串。
    
    **默认取值：**
    无
  reward_setting.code_interpreter_id
    string    **参数解释：**
    代码解释器ID，可通过[查询代码解释器列表](https://support.huaweicloud.com/api-agentarts/ListCoreCodeInterpreters.html)接口获取。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    符合UUID正则^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
    
    **默认取值：**
    不涉及。
  reward_setting.code
    string    **参数解释：**
    计算奖励的代码片段。
    
    **约束限制：**
    code类型必填。
    
    **取值范围：**
    最大长度4000。
    
    **默认取值：**
    不涉及。
  parameter_setting.actor_optimizer_lr
    string    **参数解释：**
    优化器学习率，控制模型参数更新的步长。
    
    **约束限制：**
    数值过大可能导致训练震荡，过小可能导致收敛缓慢。
    
    **取值范围：**
    科学计数法字符串，如1.0E-5。
    
    **默认取值：**
    无
  parameter_setting.train_batch_size
    integer    **参数解释：**
    批大小，单次训练迭代中使用的样本数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个样本。
    
    **默认取值：**
    无
  parameter_setting.rollout_num
    integer    **参数解释：**
    分组大小，GRPO算法中每次生成用于对比的样本组数量。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    正整数，单位为个分组。
    
    **默认取值：**
    无
  parameter_setting.epoch_num
    integer    **参数解释：**
    训练轮数，全量数据集被模型训练的次数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    取值范围：1到1000的正整数，单位为轮。
    
    **默认取值：**
    无
  parameter_setting.max_length
    integer    **参数解释：**
    最大长度，模型生成序列的最大Token数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到100000的正整数，单位为个Token。
    
    **默认取值：**
    无
  parameter_setting.ckpt_save_step
    integer    **参数解释：**
    保存频率，每隔多少个训练步保存一次模型检查点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到10000的正整数，单位为步。
    
    **默认取值：**
    无
  dataset.id
    string    **参数解释：**
    数据集ID，标识已创建的训练数据集。
    
    **取值范围：**
    真实存在的数据集ID字符串。
  dataset.version
    string    **参数解释：**
    数据集版本号。
    
    **取值范围：**
    版本号字符串。
  dataset.version_name
    string    **参数解释：**
    版本显示名称。
    
    **取值范围：**
    版本显示名称字符串。
  validation_set.id
    string    **参数解释：**
    数据集ID，标识已创建的训练数据集。
    
    **取值范围：**
    真实存在的数据集ID字符串。
  validation_set.version
    string    **参数解释：**
    数据集版本号。
    
    **取值范围：**
    版本号字符串。
  validation_set.version_name
    string    **参数解释：**
    版本显示名称。
    
    **取值范围：**
    版本显示名称字符串。
  validation_set_ratio
    integer    **参数解释：**
    验证集比例。
    
    **取值范围：**
    0到99的整数（单位：%）
  train_product_path
    string    **参数解释：**
    训练产物路径。
    
    **取值范围：**
    不涉及
  log_config.enabled
    boolean    **参数解释：**
    是否开启日志采集。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    true或false。
    
    **默认取值：**
    false
  log_config.project_id
    string    **参数解释：**
    项目ID。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  log_config.storage_mode
    string    **参数解释：**
    日志存储方式。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    prefabricate：预制，customize：自定义。
    
    **默认取值：**
    无
  log_config.group_id
    string    **参数解释：**
    日志组ID，可以通过LTS的控制台页面或者LTS日志组查询接口获取。日志组ID和日志流ID都没有指定时，使用默认的日志组和日志流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  log_config.stream_id
    string    **参数解释：**
    日志流ID，可以通过LTS的控制台页面或者LTS日志流查询接口获取。
    
    **约束限制：**
    日志组ID指定时，日志流ID必填。
    
    **取值范围：**
    长度为 0 - 64 个字符。
    
    **默认取值：**
    无
  agency_name
    string    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **取值范围：**
    有效的IAM委托名称字符串。
  status
    string    **参数解释：**
    任务状态。
    
    **取值范围：**
    draft草稿态，training训练中，stopped已停止，success成功，fail失败，deleting删除中，stopping停止中。
  fail_detail.error_code
    string    **参数解释：**
    错误码。
    
    **取值范围：**
    规范化的系统错误码字符串。
  fail_detail.error_msg
    string    **参数解释：**
    错误信息。
    
    **取值范围：**
    错误描述字符串。
  progress
    number    **参数解释：**
    任务进度，单位：%。
    
    **取值范围：**
    0.0到100.0之间的浮点数。
  created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  updated_at
    integer    **参数解释：**
    更新时间（单位：毫秒）
    
    **取值范围：**
    13位毫秒级时间戳。
  executed_at
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    13位毫秒级时间戳。
  end_at
    integer    **参数解释：**
    执行结束时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  executed_time
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    大于等于0的整数（单位：分钟）
  tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tags.[N].value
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
  "agency_name": "agency_name",
  "agent": {
    "id": "id",
    "node_id": "node_id",
    "node_type": "intent_detection",
    "type": "agent",
    "version": "version"
  },
  "created_at": 5499097924711910400,
  "dataset": {
    "id": "id",
    "version": "version",
    "version_name": "version_name"
  },
  "description": "description",
  "end_at": 6512993075189137408,
  "executed_at": 2123345576459398144,
  "executed_time": 1997469940,
  "fail_detail": {
    "error_code": "error_code",
    "error_msg": "error_msg"
  },
  "id": "id",
  "log_config": {
    "enabled": false,
    "group_id": "group_id",
    "project_id": "project_id",
    "storage_mode": "prefabricate",
    "stream_id": "stream_id"
  },
  "model_name": "model_name",
  "name": "name",
  "parameter_setting": {
    "ckpt_save_step": 100
  },
  "progress": 15.511548506979157,
  "reward_setting": {
    "apikey_credential_provider": "apikey_credential_provider",
    "code": "code",
    "code_interpreter_id": "code_interpreter_id",
    "model_name": "model_name",
    "reward_type": "rule",
    "rubric": "rubric",
    "rules": [
      {
        "function_name": "think_format_reward",
        "regex": "regex",
        "weight": 0.08008281904610115
      },
      {
        "function_name": "think_format_reward",
        "regex": "regex",
        "weight": 0.08008281904610115
      },
      {
        "function_name": "think_format_reward",
        "regex": "regex",
        "weight": 0.08008281904610115
      }
    ]
  },
  "status": "draft",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "train_agent": {
    "id": "id",
    "model_id": "model_id",
    "model_provider_id": "model_provider_id",
    "version": "version"
  },
  "train_product_path": "train_product_path",
  "training_type": "rl",
  "tuning_method": "grpo",
  "updated_at": 5199562221600970752,
  "validation_set": {
    "id": "id",
    "version": "version",
    "version_name": "version_name"
  },
  "validation_set_ratio": 59
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 409）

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
