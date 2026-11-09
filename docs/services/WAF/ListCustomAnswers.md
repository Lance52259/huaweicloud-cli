# ListCustomAnswers

查询自定义代答库列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/custom-answers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    每页数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    >=0
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF ListCustomAnswers --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].id
    string    代答库ID
  items.[N].name
    string    代答库名称
  items.[N].description
    string    代答库描述
  items.[N].answers.[N]
    array<string>    答案列表（按seq排序）
  items.[N].referenced_rules.[N].rule_id
    string    规则ID
  items.[N].referenced_rules.[N].rule_name
    string    规则名称
  items.[N].referenced_rules.[N].policy_id
    string    引用该规则的规则所属策略ID
  items.[N].referenced_rules.[N].policy_name
    string    引用该规则的规则所属策略名称
  items.[N].referenced_rules.[N].detect_opts_type
    string    规则检测选项类型，可选：atlas(黑库图库检测), immunity_atlas(白库图库豁免检测), lexicon(词库检测), compliance(合规检测), inject(注入检测), immunity_lexicon(豁免词库), supported_language(语言检测), pii(PII检测), abuse(算力滥用检测), topic_detect(话题检测)等
  items.[N].create_time
    integer    创建时间
  items.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "answers": [
        "string"
      ],
      "create_time": 0,
      "description": "string",
      "id": "string",
      "name": "string",
      "referenced_rules": [
        {
          "detect_opts_type": "string",
          "policy_id": "string",
          "policy_name": "string",
          "rule_id": "string",
          "rule_name": "string"
        }
      ],
      "update_time": 0
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
