# SetHtapQueryQueuesRule

设置当前查询队列阈值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/query-queue/rules`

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
  --query_queue_rule.query_queue_concurrency_limit
    required    integer    body    **参数解释**：
    
    查询队列并发值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  --query_queue_rule.query_queue_cpu_used_pct_limit
    required    integer    body    **参数解释**：
    
    CPU使用百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  --query_queue_rule.query_queue_max_queued_queries
    required    integer    body    **参数解释**：
    
    查询队列中的查询数量上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    非负整数。
    
    **默认值**：
    
    1024。
  --query_queue_rule.query_queue_mem_used_pct_limit
    required    integer    body    **参数解释**：
    
    内存使用百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~100的整数，0表示没有限制。
    
    **默认值**：
    
    0。
  --query_queue_rule.query_queue_pending_timeout_second
    required    integer    body    **参数解释**：
    
    查询阻塞时间上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    非负整数。
    
    **默认值**：
    
    300。
  --query_queue_rule.enable_query_queue_select
    optional    string    body    **参数解释**：
    
    查询队列开关状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：表示开启。
    - false：表示关闭。
    
    **默认值**：
    
    false。
```

## 请求示例

1. 执行 `hcloud GaussDB SetHtapQueryQueuesRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetHtapQueryQueuesRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "query_queue_rule": {
      "enable_query_queue_select": "value",
      "query_queue_concurrency_limit": 1,
      "query_queue_cpu_used_pct_limit": 1,
      "query_queue_max_queued_queries": 1,
      "query_queue_mem_used_pct_limit": 1,
      "query_queue_pending_timeout_second": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetHtapQueryQueuesRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    
    响应返回结果。 
    
    **取值范围**：
    
    - success：成功。
    - failed：失败。
  msg
    string    **参数解释**：
    
    响应错误信息。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "success",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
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
