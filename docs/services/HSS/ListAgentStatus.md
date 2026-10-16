# ListAgentStatus

查询Agent历史状态列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/agent/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_id
    required    string    query    **参数解释**:
    Agent的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --abnormal_reason
    optional    string    query    **参数解释**:
    异常原因
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**：
    agent状态
    **约束限制**:
    不涉及
    **取值范围**:
    -not_installed：未安装
    -online：在线
    -offline：离线
    -install_failed：安装失败
    -installing：安装中
    
    **默认取值**:
    不涉及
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
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListAgentStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAgentStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "abnormal_reason": "value",
    "agent_id": "value",
    "agent_status": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListAgentStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    记录总数
    **取值范围**:
    最小值0，最大值10
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    包含如下3种。
    - online：在线。
    - offline：离线。
    - agent_protect_interrupted：防护中断。
  data_list.[N].status_time
    integer    **参数解释**：
    agent状态时间，采用时间戳，默认毫秒
    **取值范围**：
    0-4824695185000
  data_list.[N].abnormal_reason
    string    **参数解释**：
    异常原因
    **取值范围**：
    字符长度0-512位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "abnormal_reason": "静默",
      "agent_status": "online",
      "status_time": 1739341824380
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
