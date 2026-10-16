# UpdateHtapQueryQueuesControl

开启或者关闭查询队列功能。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/htap/query-queue/switch`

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
  --enable_query_queue_select
    required    string    body    **参数解释**：
    
    查询队列的开关状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：表示开启。
    - false：表示关闭。
    
    **默认值**：
    
    false。
```

## 请求示例

```bash
hcloud GaussDB UpdateHtapQueryQueuesControl --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value --enable_query_queue_select=value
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
