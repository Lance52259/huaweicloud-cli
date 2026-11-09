# CreateOpsSynthesisTask

该接口用于利用大模型能力发起异步的数据合成任务，通过种子数据泛化（Seed-based Generalization）等手段自动生成高质量、多样化的训练或评测样本。
适用场景：
- 数据样本扩充：在现有数据量不足时，基于少量种子数据生成大规模同分布的模拟数据，提升模型训练效果。
- 边界场景覆盖：通过 AI 模拟生成罕见或特定领域的对话记录，增强评测集对极端情况（Edge Cases）的覆盖度。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets-synthesis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    **参数解释：**  
    数据合成任务的显示名称，用于在任务列表中进行识别与检索。
    **约束限制：**  
    长度为2-100个字符。
    **取值范围：**  
    任意字符串。
    **默认取值：**  
    不涉及。
  --sample_count
    required    integer    body    **参数解释：**  
    期望通过本次合成任务产出的目标样本总数。
    **约束限制：**  
    1-500之间的整数。
    **取值范围：**  
    1-500。
    **默认取值：**  
    不涉及。
  --scenario_type
    required    string    body    **参数解释：**  
    指定数据合成的具体逻辑场景。
    **约束限制：**  
    必填，仅支持枚举值。字符长度1-100。
    **取值范围：**  
    字符长度1-100，seed_data (基于种子数据生成)。
    **默认取值：**  
    不涉及。
  --schemas.[N].name
    required    string    body    **参数解释：**  
    合成字段的名称。
    **取值范围：**  
    长度1-100字符，由字母、数字、下划线组成。
  --account_id
    optional    string    body    **参数解释：**
    租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    由英文字母、数字及连字符(-)、下划线(_)组成的0~64个字符的字符串。
    **默认取值：**
    不涉及。
  --model_config.frequency_penalty
    optional    number    body    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  --model_config.max_tokens
    optional    integer    body    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  --model_config.model_id
    optional    string    body    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  --model_config.model_name
    optional    string    body    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  --model_config.temperature
    optional    number    body    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  --model_config.top_p
    optional    number    body    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  --scenario_description
    optional    string    body    **参数解释：**  
    对合成任务背景的详细描述，辅助模型更好地理解合成目标。
    **约束限制：**  
    1-4000个字符。
    **取值范围：**  
    字符长度1-4000，由用户定义的业务背景描述。
    **默认取值：**  
    不涉及。
  --schemas.[N].description
    optional    string    body    **参数解释：**  
    合成字段的业务含义描述。
    **取值范围：**  
    任意字符串。
  --schemas.[N].synthesis_requirement
    optional    string    body    **参数解释：**  
    合成要求，用于指导LLM生成该字段的思考路径。
    **取值范围：**  
    0-4000字符，详细的指令说明。
  --seed_data.dataset_id
    optional    string    body    **参数解释：**  
    种子评测集的唯一标识符，通过数据集列表接口获取。
    **约束限制：**  
    0-64个字符；当type为dataset时必填。
    **取值范围：**  
    字符长度0-64，已存在的评测集ID。
    **默认取值：**  
    不涉及。
  --seed_data.dataset_version_id
    optional    string    body    **参数解释：**  
    指定种子评测集的具体版本标识。
    **约束限制：**  
    0-64个字符。
    **取值范围：**  
    已发布或草稿版本的ID。
    **默认取值：**  
    指向草稿版本。
  --seed_data.type
    optional    string    body    **参数解释：**  
    指定种子数据的来源类型。
    **约束限制：**  
    枚举值。
    **取值范围：**  
    字符长度1-100，dataset(平台评测集),file(本地上传文件)。
    **默认取值：**  
    不涉及。
  --status
    optional    string    body    **参数解释：**  
    任务创建后的初始执行状态。
    **约束限制：**  
    字符长度1-100，枚举类型。
    **取值范围：**  
    字符长度1-100，pending(仅保存草稿)，running(立即启动运行)。
    **默认取值：**  
    pending。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateOpsSynthesisTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsSynthesisTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "model_config": {
      "frequency_penalty": 0,
      "max_tokens": 4096,
      "model_id": "1749615103",
      "model_name": "豆包·1.6·自动深度思考",
      "temperature": 0.1,
      "top_p": 0.7
    },
    "name": "从现有数据演化生成技术面试题",
    "sample_count": 50,
    "scenario_description": "基于现有100条React问答，生成50条更复杂的面试题",
    "scenario_type": "seed_data",
    "schemas": [
      {
        "description": "作为输入投递给评测对象",
        "name": "input",
        "synthesis_requirement": "生成技术深度适中、具有实践意义的React问题。"
      }
    ],
    "seed_data": {
      "dataset_id": "c3c2571d-a8b0-4447-8b79-a67cac076768",
      "dataset_version_id": "c3c2571d-a8b0-4447-8b79-a67cac076768",
      "type": "dataset"
    },
    "status": "pending"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateOpsSynthesisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**  
    系统生成的合成任务唯一标识符。
    **取值范围：**  
    符合通用唯一识别码(UUID)标准的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "task_uuid"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
