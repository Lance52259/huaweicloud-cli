# ShowHtapProcessList

查询HTAP实例当前会话。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/htap/process`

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
    
    HTAP标准版实例ID，严格匹配UUID规则。可通过调用[查询HTAP实例列表](https://support.huaweicloud.com/api-taurusdb/ListHtapInstanceInfo.html)接口获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认值**：
    
    不涉及。
  --limit
    optional    string    query    **参数解释**：            
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认值**：
    
    100。
  --offset
    optional    string    query    **参数解释**：            
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0
    
    **默认值**：
    
    0。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowHtapProcessList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowHtapProcessList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowHtapProcessList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  process_list.[N].id
    string    **参数解释**：
    
    会话ID。  
    
    **取值范围**：
    
    不涉及。
  process_list.[N].user
    string    **参数解释**：
    
    会话用户名。  
    
    **取值范围**：
    
    不涉及。
  process_list.[N].host
    string    **参数解释**：
    
    会话主机。  
    
    **取值范围**：
    
    不涉及。
  process_list.[N].state
    string    **参数解释**：
    
    会话状态。
    
    **取值范围**：
    
    不涉及。
  process_list.[N].database
    string    **参数解释**：
    
    会话对应数据库。  
    
    **取值范围**：
    
    不涉及。
  process_list.[N].sql_statement
    string    **参数解释**：
    
    会话执行的SQL语句。  
    
    **取值范围**：
    
    不涉及。
  process_list.[N].duration
    number    **参数解释**：
    
    会话持续时间，单位是秒。
    
    **取值范围**：
    
    不涉及。
  process_list.[N].command
    string    **参数解释**：
    
    会话命令类型。  
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "process_list": [
    {
      "command": "Query",
      "database": "sys",
      "duration": 10,
      "host": "host",
      "id": "1",
      "sql_statement": "show full processlist",
      "state": "OK",
      "user": "user"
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
