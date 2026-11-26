# BatchUpdateRuleStatus

批量更新规则状态及优先级。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/batch-update`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    1-1000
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

1. **获取操作参数JSON骨架**

执行 `hcloud CDN BatchUpdateRuleStatus/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rules": [
      {
        "priority": 0,
        "rule_id": "string",
        "status": "string"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
