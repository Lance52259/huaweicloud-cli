# ExecuteQaChat

用户调用该接口和机器人进行聊天。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/qabots/{{qabot_id}}/chat`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    机器人标识符，qabot编号，UUID格式。
  --question
    required    string    body    用户输入
  --chat_enable
    optional    boolean    body    默认false
    true：使用内部闲聊语料进行兜底
    false：不使用闲聊兜底
  --extends.domain_ids.[N]
    optional    array<string>    body    领域列表，多个领域用分号隔开。如果设置了领域且领域不为空，就从这些领域中匹配答案，否则就从该用户的全部知识库匹配答案。
    
    当前最多支持10个领域。
  --extends.return_all_answers
    optional    boolean    body    是否返回所有类型的回答
  --extends.source
    optional    string    body    问题来源
    其他支持用户自定义，最终体现在问答日志里
  --extends.tag_ids.should.[N]
    optional    array<string>    body    必须要包含其中之一的答案标签id列表
  --query_types.[N]
    optional    array<integer>    body    指定发送的机器人类型集合。
    
    0 知识库问答。
    
    1 技能问答。
    
    2 闲聊问答。
    
    3 图谱问答。
    
    4 文档问答。
    
    5 表格问答。
    
    非必填字段。如果不填，会使用默认的机器人融合策略。
  --session_id
    optional    string    body    会话标识符，UUID格式。如：c04e6f7b-61d7-4a2d-a0c8-f9ecd2f62359。
    
    每次对话开启，机器人创建会话id，下次请求中传入该id表示继续该轮对话，每轮会话有效时间为2分钟。
    若传入的会话id已过期或者为空，则机器人会重新创建新的会话id（重新创建会话id会消耗一定时间）。
  --user_id
    optional    string    body    用户id，在日志中用于标识不通用户，可以为任意String
```

## 请求示例

1. 执行 `hcloud CBS ExecuteQaChat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteQaChat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chat_enable": true,
    "extends": {
      "domain_ids": [
        {}
      ],
      "return_all_answers": true,
      "source": "value",
      "tag_ids": {
        "should": [
          {}
        ]
      }
    },
    "query_types": [
      {}
    ],
    "question": "value",
    "session_id": "value",
    "user_id": "value"
  },
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  }
}
```

```bash
hcloud CBS ExecuteQaChat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  reply_type
    integer    回复类型：
    0   问答型机器人回复。
    1   任务型机器人回复。
    2   闲聊回复。
    3   图谱问答回复。
    4   文档问答回复。
    5   表格问答回复。
  qabot_answers.answers.[N].qa_pair_id
    string    问答对ID。
  qabot_answers.answers.[N].st_question
    string    标准问题。
  qabot_answers.answers.[N].answer
    string    知识库答案，包含该字段的回答为直接回答，未包含该字段的是推荐回答。
  qabot_answers.answers.[N].score
    number    相似度得分，精确到小数点后3位。
  qabot_answers.answers.[N].domain
    string    所属领域。
  qabot_answers.answers.[N].top_score_question
    string    最高评分的扩展问或标准问，当关闭内部阈值处理时返回。
  qabot_answers.recommend_answers.[N].qa_pair_id
    string    问答对ID。
  qabot_answers.recommend_answers.[N].st_question
    string    标准问题。
  qabot_answers.recommend_answers.[N].score
    number    相似度得分，精确到小数点后3位。
  qabot_answers.recommend_answers.[N].domain
    string    所属领域。
  qabot_answers.recommend_answers.[N].top_score_question
    string    最高评分的扩展问或标准问。
  chat_answers.answer
    string    答案。
  chat_answers.score
    number    闲聊的置信度，范围:0.0~1.0  0.0表示兜底回复
  taskbot_answers.answer
    string    答案。
  taskbot_answers.skill_id
    string    技能ID。
  taskbot_answers.skill_responses.[N].skill_id
    string    技能ID。
  taskbot_answers.skill_responses.[N].skill_version
    string    技能模型版本。
  taskbot_answers.skill_responses.[N].frame.intention
    string    意图
  taskbot_answers.skill_responses.[N].frame.confidence
    number    命中意图置信度。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_id
    string    槽位ID。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_name
    string    槽位名称。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_values.[N].word
    string    词。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_values.[N].norm_word
    string    归一化后的标准词。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_values.[N].begin_position
    integer    词的起始位置。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_values.[N].end_position
    integer    词的结束位置。
  taskbot_answers.skill_responses.[N].frame.current_slots.[N].slot_identification
    string    槽位标识。
  taskbot_answers.skill_responses.[N].frame.history_slots.[N].slot_name
    string    槽位名称。
  taskbot_answers.skill_responses.[N].frame.history_slots.[N].slot_values.[N].word
    string    词
  taskbot_answers.skill_responses.[N].frame.history_slots.[N].slot_values.[N].norm_word
    string    归一化后的词
  taskbot_answers.skill_responses.[N].frame.history_slots.[N].slot_identification
    string    用户设置的槽位标识。
  taskbot_answers.skill_responses.[N].frame.reply
    string    机器人回复。
  taskbot_answers.skill_responses.[N].frame.task_complete
    boolean    任务是否完成。
  taskbot_answers.skill_responses.[N].frame.flow_complete
    boolean    对话流程是否完成。
  taskbot_answers.skill_responses.[N].frame.candidate_words.[N]
    array<string>    候选词。
  taskbot_answers.skill_responses.[N].frame.intention_alias
    string    意图名称
  taskbot_answers.skill_responses.[N].candidate.candidate_intention
    string    候选意图。
  taskbot_answers.skill_responses.[N].candidate.candidate_confidence
    number    候选意图置信度。
  taskbot_answers.skill_responses.[N].locked
    boolean    技能是否锁定。
  taskbot_answers.skill_responses.[N].related_intenions.[N].intention
    string    意图名称。
  taskbot_answers.skill_responses.[N].related_intenions.[N].confidence
    number    意图置信度。
  docqa_answers.answer
    string    答案。
  docqa_answers.score
    number    置信度。
  docqa_answers.question
    string    问题。
  docqa_answers.answer_detail.answer
    string    答案。
  docqa_answers.answer_detail.doc_id
    string    文档ID。
  docqa_answers.answer_detail.end_index
    integer    答案结束下标。
  docqa_answers.answer_detail.paragraph_score
    number    段落评分。
  docqa_answers.answer_detail.paragraph_text
    string    段落文字。
  docqa_answers.answer_detail.phrase_score
    number    文档问答阅读理解评分。
  docqa_answers.answer_detail.start_index
    integer    答案开始下标。
  docqa_answers.answer_detail.total_score
    number    文档问答总评分。
  docqa_answers.answer_detail.paragraph_number
    integer    段落在文档中的编号。
  docqa_answers.details.[N].answer
    string    答案。
  docqa_answers.details.[N].doc_id
    string    文档ID。
  docqa_answers.details.[N].end_index
    integer    答案结束下标。
  docqa_answers.details.[N].paragraph_score
    number    段落评分。
  docqa_answers.details.[N].paragraph_text
    string    段落文字。
  docqa_answers.details.[N].phrase_score
    number    文档问答阅读理解评分。
  docqa_answers.details.[N].start_index
    integer    答案开始下标。
  docqa_answers.details.[N].total_score
    number    文档问答总评分。
  docqa_answers.details.[N].paragraph_number
    integer    段落在文档中的编号。
  tableqa_answers.answer
    string    表格问答答案。
  tableqa_answers.score
    number    评分。
  tableqa_answers.table_id
    string    表格ID。
  session_id
    string    会话ID，在下一次请求中传入改id表示继续会话。
  kbqa_answers.answer
    string    答案。
  kbqa_answers.score
    number    答案评分。
  request_id
    string    请求ID。用来标记调用失败时，用来标记本次问答。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qabot_answers": {
    "answers": [
      {
        "answer": "桌面云打不开了",
        "domain": "桌面云",
        "qa_pair_id": "305cd440-ab4f-4704-9b30-ffa4e82a5606",
        "score": 1,
        "st_question": "桌面云打不开"
      }
    ]
  },
  "reply_type": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0011",
  "error_msg": "auth failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
