# ListAuraStatementRecords

查询SQL执行记录。 查询指定Session下的SQL执行记录。 输入workspace_id，session_id，statement_id（可选），status（可选），分页查询参数limit和marker；输出此会话下SQL执行记录。 此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-statement-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    query    **参数解释**：通过name检索Endpoint的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --end_time
    optional    integer    query    **参数解释**：statement记录列表查询结束时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --endpoint_id
    optional    string    query    **参数解释**：通过ID检索Endpoint的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：上一页中最后一条记录id，查询第一页时传空值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --session_id
    optional    string    query    **参数解释**：Session的ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --source
    optional    integer    query    **参数解释**：执行sql来源。
    **约束限制**：不涉及。
    **取值范围**：
      - 0：API。
      - 1：Console。
    **默认取值**：不涉及。
  --start_time
    optional    integer    query    **参数解释**： statement记录列表查询起始时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --statement_id
    optional    string    query    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：状态过滤，支持一种状态查询，默认查询所有。
    **约束限制**：不涉及。
    **取值范围**：
      - CANCELED：已取消。
      - FAILED：失败。
      - SUCCESSFUL：成功。
      - RUNNING：运行中。
      - SUBMITTED：已提交。
      - ERROR：错误。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud AIDataLake ListAuraStatementRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListAuraStatementRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "endpoint_id": "value",
    "endpoint_name": "value",
    "limit": 1,
    "marker": "value",
    "session_id": "value",
    "source": 1,
    "start_time": 1,
    "statement_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud AIDataLake ListAuraStatementRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
