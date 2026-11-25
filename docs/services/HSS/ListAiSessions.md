# ListAiSessions

查询AI会话列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ai/sessions/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --limit
    optional    integer    body    **参数解释**：
    查询数量
    **约束限制**：
    不涉及
    **取值范围**：
    1~200
    **默认取值**：
    不涉及
  --offset
    optional    integer    body    **参数解释**：
    查询起始位置
    **约束限制**：
    不涉及
    **取值范围**：
    0~2000000
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ListAiSessions --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    AI会话总数
    **取值范围**：
    0~2000000
  data_list.[N].session_id
    string    **参数解释**：
    会话ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].agent_name
    string    **参数解释**：
    智能体名字
    **取值范围**：
    字符长度为1-128位
  data_list.[N].agent_id
    string    **参数解释**：
    智能体ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].runtime_name
    string    **参数解释**：
    智能体运行时名字
    **取值范围**：
    字符长度为1-128位
  data_list.[N].runtime_id
    string    **参数解释**：
    智能体运行时ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].image_url
    string    **参数解释**：
    运行镜像地址
    **取值范围**：
    字符长度为1-128位
  data_list.[N].sdk_status
    string    **参数解释**：
    SDK检测状态
    **取值范围**：
    - open：开启
    - close：关闭
  data_list.[N].start_time
    integer    **参数解释**：
    会话开启时间，毫秒时间戳
    **取值范围**：
    0~9223372036854775807
  data_list.[N].last_chat_time
    integer    **参数解释**：
    会话上次对话时间，毫秒时间戳
    **取值范围**：
    0~9223372036854775807
  data_list.[N].run_duration
    integer    **参数解释**：
    会话运行时长，单位为秒
    **取值范围**：
    0~2147483647
  data_list.[N].security_tokens
    integer    **参数解释**：
    消耗的token数量
    **取值范围**：
    0~2147483647
  data_list.[N].source
    string    **参数解释**：
    智能体的来源
    **取值范围**：
    - AgentArts
    - OfficeClaw
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "agent_name": "name123",
      "image_url": "swr.xxx.com/agentarts-studio/jiuwen-runtime-public",
      "last_chat_time": 1747738843456,
      "run_duration": 3600,
      "runtime_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "runtime_name": "name123",
      "sdk_status": "open",
      "security_tokens": 10,
      "session_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "source": "OfficeClaw",
      "start_time": 1747738843456
    }
  ],
  "total_num": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
