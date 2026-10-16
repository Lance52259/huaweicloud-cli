# ShowSessionOverview

查询数据库实例节点的实时会话概览信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/session-overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowSessionOverview --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  active_num
    string    **参数解释**:
    实时会话的活跃会话数。
    **取值范围**:
    不涉及。
  total_num
    string    **参数解释**:
    实时会话的总会话数。
    **取值范围**:
    不涉及。
  slow_sql_num
    string    **参数解释**:
    实时会话中的慢SQL数量。
    **取值范围**:
    不涉及。
  lock_num
    string    **参数解释**:
    实时会话中的锁等会话数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_num": "55",
  "lock_num": "2",
  "slow_sql_num": "10",
  "total_num": "100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
