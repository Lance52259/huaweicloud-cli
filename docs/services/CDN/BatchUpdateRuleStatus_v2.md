# BatchUpdateRuleStatus

批量更新规则状态及优先级。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/batch-update`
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
  --rules.[N].rule_id
    required    string    body    **参数解释：**
    规则ID，可以通过查询规则引擎列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].priority
    optional    integer    body    **参数解释：**
    此条规则的优先级，数值越大，优先级越高
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  --rules.[N].status
    optional    string    body    **参数解释：**
    是否开启规则
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CDN BatchUpdateRuleStatus/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rules": [
      {
        "priority": 1,
        "rule_id": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
