# PostRequests

问答服务的输入为用户提问，输出是与输入最匹配的Top N(默认为top5)个知识点，知识点按得分从高到低排序。

说明： 
返回知识点如果含有答案字段（answer），则表示返回匹配成功结果，如果没有答案字段，则表示推荐结果。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/qabots/{{qabot_id}}/requests`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式，如：303a0a00-c88a-43e3-aa2f-d5b8b9832b02。
  --question
    required    string    body    用户输入
  --chat_enable
    optional    boolean    body    默认false
    true：使用内部闲聊语料进行兜底
    false：不使用闲聊兜底
  --extends.domains.[N]
    optional    array<string>    body    领域列表，多个领域用分号隔开。如果设置了领域且领域不为空，就从这些领域中匹配答案，否则就从该用户的全部知识库匹配答案。
    
    当前最多支持10个领域。
  --extends.top
    optional    integer    body    返回答案数量，默认为5，取值范围1~10。
  --operate_type
    optional    integer    body    调用接口时候传入，用以标记的问答的行为，默认为0，最终会展示在问答日志里。 0 用户输入 1 单击热点问题 3 单击推荐问题 4 单击问题提示
  --session_id
    optional    string    body    会话标识符，UUID格式。如：c04e6f7b-61d7-4a2d-a0c8-f9ecd2f62359。
    
    每次对话开启，机器人创建会话id，下次请求中传入该id表示继续该轮对话，每轮会话有效时间为2分钟。
    若传入的会话id已过期或者为空，则机器人会重新创建新的会话id（重新创建会话id会消耗一定时间）。
  --threshold_enable
    optional    boolean    body    true：启动内部阈值 返回经过阈值处理之后的答案。
    false：不启用内部阈值 返回原答案。
  --user_id
    optional    string    body    用户id，在日志中用于标识不通用户，可以为任意String
```

## 请求示例

1. 执行 `hcloud CBS PostRequests --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS PostRequests --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chat_enable": true,
    "extends": {
      "domains": [
        {}
      ],
      "top": 1
    },
    "operate_type": 1,
    "question": "value",
    "session_id": "value",
    "threshold_enable": true,
    "user_id": "value"
  },
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  }
}
```

```bash
hcloud CBS PostRequests --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
    
    调用失败时无此字段。
  question
    string    问题。
    
    调用失败时无此字段。
  answers.[N].qa_pair_id
    string    Answers.
  answers.[N].st_question
    string    标准问题。
  answers.[N].score
    number    相似度得分，精确到小数点后3位。
  answers.[N].domain
    string    Domain.
  answers.[N].answer
    string    答案。
  answers.[N].ex_questions.[N].content
    string    扩展问题。
  extends.domains.[N]
    array<string>    领域列表，多个领域用分号隔开。如果设置了领域且领域不为空，就从这些领域中匹配答案，否则就从该用户的全部知识库匹配答案。
    
    当前最多支持10个领域。
  extends.top
    integer    返回答案数量，默认为5，取值范围1~10。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "answers": [
    {
      "answer": "用户账号不对",
      "domain": "桌面云",
      "qa_pair_id": "123",
      "score": 0.952,
      "st_question": "桌面云打开不了"
    },
    {
      "answer": "用户账号不对",
      "domain": "桌面云",
      "qa_pair_id": "123",
      "score": 0.901,
      "st_question": "桌面云打开不了了"
    },
    {
      "answer": "桌面云是可以远程办公的系统",
      "domain": "桌面云",
      "qa_pair_id": "123",
      "score": 0.352,
      "st_question": "桌面云是啥"
    },
    {
      "answer": "请检查下显示器是否开启",
      "domain": "桌面云",
      "qa_pair_id": "123",
      "score": 0.352,
      "st_question": "电脑桌面打不开"
    }
  ],
  "question": "桌面云打不开",
  "request_id": "303a0a00-c88a"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0022",
  "error_msg": "session_id can not be null"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
