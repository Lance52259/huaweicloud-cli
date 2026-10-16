# ShowAutoSqlLimitingLog

查询自治限流执行记录。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/auto-sql-limiting/log`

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
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    
    节点ID。
    
    获取方法请参见[查询实例详情](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    节点角色必须为主节点。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowAutoSqlLimitingLog --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logs.[N].node_id
    string    **参数解释**：
    
    节点ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  logs.[N].pattern
    string    **参数解释**：
    
    SQL限流规则。
    
    **取值范围**：
    
    由一个或多个关键字（最多为128个关键字）组成，关键字之间通过"~"分隔符分开，如select~from~t1。规则中不能包含‘\’、中英文逗号、‘~~’，不能以‘~’结尾。
    
    **默认取值**：
    
    不涉及。
  logs.[N].sql_type
    string    **参数解释**：
    
    限流类型。
    
    **取值范围**：
    
    SELECT。
    
    **默认取值**：
    
    不涉及。
  logs.[N].max_concurrency
    integer    **参数解释**：
    
    最大并发数。
    
    **取值范围**：
    
    [0~1000000000]。
    
    **默认取值**：
    
    不涉及。
  logs.[N].create_at
    integer    **参数解释**：
    
    限流开始时间戳。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  logs.[N].expire_at
    integer    **参数解释**：
    
    限流失效时间戳。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [
    {
      "create_at": 1760154476000,
      "expite_at": 1760154536000,
      "max_concurreny": 10,
      "node_id": "a4e0f43f6ee2459fa3ac27474cb5991cno07",
      "pattern": "SELECT~SLEEP~LIMIT",
      "sql_type": "SELECT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
