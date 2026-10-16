# ShowAutoCesAlarm

查询当前用户自动告警配置

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/auto-ces-alarm`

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
  --engine
    optional    string    query    **参数解释**：
    
    数据库引擎。
    
    **约束限制**：
    
    不涉及。
```

## 请求示例

```bash
hcloud RDS ShowAutoCesAlarm --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "entities": [
    {
      "alarm_id": "al16908078013717jEgojzo8",
      "created_at": 1683339579161,
      "domain_id": "05491c53e680d4e80f60c007evd35fc0",
      "domain_name": "account_name",
      "engine_name": "mysql",
      "id": "cd8fc267492d4efab6a62501d6acf5e1",
      "new_instance_default": true,
      "project_id": "54623db08b174c858ba77002aa7923a3",
      "project_name": "project_name",
      "switch_status": "closed",
      "topic_urn": "urn:smn:xxx:54623db08b174c858ba77002aa7923a3:AUTO_ALARM_NOTIFY_TOPIC_MYSQL_mysql_54623db08b174c858ba77002aa7923a3",
      "updated_at": 1760001523537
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
