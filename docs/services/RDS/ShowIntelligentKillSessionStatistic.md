# ShowIntelligentKillSessionStatistic

查询一键kill会话实时统计信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/intelligent-kill-session/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
  --node_id
    optional    string    query    **参数解释**：
    
    节点ID。
    
    **约束限制**：
    
    只有当实例为集群版时该参数有效。
```

## 请求示例

```bash
hcloud RDS ShowIntelligentKillSessionStatistic --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "advice_concurrency": "5",
      "avg_time": 3.5,
      "count": 4,
      "ids": [
        123,
        124,
        125,
        126
      ],
      "keyword": "SELECT~FROM~table~WHERE~id",
      "max_time": 5,
      "raw_sql_text": "select *from db1",
      "strategy": "top3_count",
      "total_time": 14,
      "type": "kill"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
