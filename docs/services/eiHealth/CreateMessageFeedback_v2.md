# CreateMessageFeedback

创建问答内容反馈。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/messages/{{message_id}}/feedback`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chat_id
    required    string    path    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --message_id
    required    string    path    **参数解释**：
    问答ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    反馈类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * upvote：点赞
    * downvote：点踩
    * none：取消反馈
    **默认取值**：
    不涉及
  --content
    optional    string    body    **参数解释**：
    反馈内容。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[0-1000]个字符。
    **默认取值**：
    不涉及
  --labels.[N]
    optional    array<string>    body    **参数解释**：
    反馈标签。
    **约束限制**：
    不涉及
    **取值范围**：
    * others：其他
    * professional：内容专业
    * helpful：有帮助
    * unprofessional：不专业
    * unhelpful ：没有帮助
    * unsafe：有害/不安全
    * misinformation：虚假信息
    * download_successful：下载数据成功
    * promising：生成分子有价值
    * synthesizable：合成可行性高
    * validated：运行结果与实验相符
    * download_failed：下载数据失败
    * unpromising：生成分子没价值
    * hard_to_synthesize：较难合成
    * not_validated：运行结果与实验相悖
    * plan_validated：规划步骤与预期相符
    * accurate_results：执行结果准确
    * high_performance：运行速度快
    * plan_flawed：规划步骤不合理
    * inaccurate_results：选择算法不准确
    * low_performance：运行速度慢
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateMessageFeedback/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateMessageFeedback/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "string",
    "labels": [
      {}
    ],
    "type": "upvote"
  },
  "path": {
    "chat_id": "value",
    "message_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateMessageFeedback/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
