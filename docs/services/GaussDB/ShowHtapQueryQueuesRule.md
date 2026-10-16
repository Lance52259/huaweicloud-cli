# ShowHtapQueryQueuesRule

查询当前查询队列开关和阈值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/query-queue/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    HTAP标准版实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowHtapQueryQueuesRule --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  query_queue_rule.query_queue_max_queued_queries
    integer    **参数解释**：
    
    查询队列中的查询数量上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    非负整数。
    
    **默认值**：
    
    1024。
  query_queue_rule.query_queue_pending_timeout_second
    integer    **参数解释**：
    
    查询阻塞时间上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    非负整数。
    
    **默认值**：
    
    300。
  query_queue_rule.query_queue_concurrency_limit
    integer    **参数解释**：
    
    查询队列并发值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  query_queue_rule.query_queue_mem_used_pct_limit
    integer    **参数解释**：
    
    内存使用百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  query_queue_rule.query_queue_cpu_used_pct_limit
    integer    **参数解释**：
    
    CPU使用百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  query_queue_rule.enable_query_queue_select
    string    **参数解释**：
    
    查询队列开关状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：表示开启。
    - false：表示关闭。
    
    **默认值**：
    
    false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "query_queue_rule": [
    {
      "enable_query_queue_select": "true",
      "query_queue_concurrency_limit": 0,
      "query_queue_cpu_used_pct_limit": 0,
      "query_queue_max_queued_queries": 1024,
      "query_queue_mem_used_pct_limit": 0,
      "query_queue_pending_timeout_second": 300
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
