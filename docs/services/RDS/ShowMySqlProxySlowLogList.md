# ShowMySqlProxySlowLogList

查询数据库代理慢日志信息列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/slow-log`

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
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --proxy_id
    required    string    path    **参数解释**：
    
    数据库代理ID，此参数是数据库代理的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    integer    query    **参数解释**：
    
    查询结束时间，毫秒级时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --start_time
    required    integer    query    **参数解释**：
    
    查询开始时间，毫秒级时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --line_num
    optional    string    query    **参数解释**：
    
    每次查询起始记录ID。首次查询可不传，后续传入返回值中的line_num以获取后续动态加载的数据。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --per_page
    optional    integer    query    **参数解释**：
    
    每页条数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    10。
```

## 请求示例

1. 执行 `hcloud RDS ShowMySqlProxySlowLogList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ShowMySqlProxySlowLogList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  },
  "query": {
    "end_time": 1,
    "line_num": "value",
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud RDS ShowMySqlProxySlowLogList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lts_slow_log_enabled": "on",
  "slow_log_column": [
    "source_ip",
    "desc_ip",
    "user",
    "reaction_time",
    "trace_id",
    "sql",
    "start_time",
    "end_time",
    "line_num"
  ],
  "slow_log_list": [
    {
      "desc_ip": "192.168.6.206",
      "end_time": "1706011861305",
      "line_num": "1706011859304000000",
      "reaction_time": "2001",
      "source_ip": "192.168.7.152",
      "sql": "select sleep(2)",
      "start_time": "1706011859304",
      "trace_id": "f2502f168040000",
      "user": "root"
    }
  ],
  "slow_log_query_time": "500",
  "support_switch_lts_slow_log": true,
  "total_count": "1"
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
