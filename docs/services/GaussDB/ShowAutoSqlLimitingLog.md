# ShowAutoSqlLimitingLog

查询自治限流执行记录。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/auto-sql-limiting/log`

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

## 响应结构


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
