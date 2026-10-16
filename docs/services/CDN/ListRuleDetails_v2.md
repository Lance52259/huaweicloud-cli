# ListRuleDetails

查询规则引擎列表。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/domains/{{domain_name}}/rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    **参数解释：**
    加速域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN ListRuleDetails/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "conditions": {
        "match": {
          "criteria": [
            {
              "case_sensitive": false,
              "match_pattern": [
                "HTTP"
              ],
              "match_target_name": "example",
              "match_target_type": "scheme",
              "match_type": "contains",
              "negate": false
            }
          ],
          "logic": "and"
        }
      },
      "name": "example",
      "priority": 1,
      "rule_id": "example***********************id",
      "status": "on"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
