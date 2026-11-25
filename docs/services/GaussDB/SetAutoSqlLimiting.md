# SetAutoSqlLimiting

开启自治限流。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-sql-limiting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].active_sessions
    required    integer    body    **参数解释**：
    
    限流策略活跃会话数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [1~5000]。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].clear_time
    required    integer    body    **参数解释**：
    
    每次最大限流时长（分钟）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [1~1440]。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].condition
    required    string    body    **参数解释**：
    
    限流策略CPU利用率和活跃会话数的关联关系。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
      - and：且。
      - or：或。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].cpu_usage
    required    integer    body    **参数解释**：
    
    限流策略CPU利用率。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [70~100]。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].duration
    required    integer    body    **参数解释**：
    
    限流策略满足限流条件的事件持续时间（分钟）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [2~60]。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].end_time
    required    string    body    **参数解释**：
    
    自治限流规则每天生效结束时间。
    
    **约束限制**：
    
    格式为 "hh:mm"。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].max_concurrency
    required    integer    body    **参数解释**：
    
    最大并发数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [0~1000000000]。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].node_id
    required    string    body    **参数解释**：
    
    节点ID。
    
    获取方法请参见[查询实例详情](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    节点角色必须为主节点。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].retain_sql_rule
    required    boolean    body    **参数解释**：
    
    是否保留已有的SQL限流规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
      - true：保留已有的SQL限流规则。
      - false：清理已有的SQL限流规则。
    
    **默认取值**：
    
    不涉及。
  --auto_sql_limiting_rules.[N].start_time
    required    string    body    **参数解释**：
    
    自治限流规则每天生效开始时间。
    
    **约束限制**：
    
    格式为 "hh:mm"。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB SetAutoSqlLimiting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetAutoSqlLimiting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_sql_limiting_rules": [
      {
        "active_sessions": 2,
        "clear_time": 2,
        "condition": "and",
        "cpu_usage": 70,
        "duration": 30,
        "end_time": "01:01",
        "max_concurrency": 10,
        "node_id": "a4e0f43f6ee2459fa3ac27474cb5991cno07",
        "retain_sql_rule": true,
        "start_time": "00:00"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB SetAutoSqlLimiting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "aef6a470-fb63-4d5b-b644-12ead7e019b3"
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
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
