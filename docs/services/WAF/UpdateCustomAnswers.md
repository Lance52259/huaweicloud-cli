# UpdateCustomAnswers

更新自定义代答库

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/aiguard/custom-answers/{{answer_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --answer_id
    required    string    path    **参数解释：**
    代答库ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --answers.[N]
    optional    array<string>    body    答案列表（全量替换）
  --description
    optional    string    body    代答库描述
  --name
    optional    string    body    代答库名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateCustomAnswers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateCustomAnswers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "answers": [
      {}
    ],
    "description": "string",
    "name": "string"
  },
  "path": {
    "answer_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateCustomAnswers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    代答库ID
  name
    string    代答库名称
  description
    string    代答库描述
  answers.[N]
    array<string>    答案列表（按seq排序）
  referenced_rules.[N].rule_id
    string    规则ID
  referenced_rules.[N].rule_name
    string    规则名称
  referenced_rules.[N].policy_id
    string    引用该规则的规则所属策略ID
  referenced_rules.[N].policy_name
    string    引用该规则的规则所属策略名称
  referenced_rules.[N].detect_opts_type
    string    规则检测选项类型，可选：atlas(黑库图库检测), immunity_atlas(白库图库豁免检测), lexicon(词库检测), compliance(合规检测), inject(注入检测), immunity_lexicon(豁免词库), supported_language(语言检测), pii(PII检测), abuse(算力滥用检测), topic_detect(话题检测)等
  create_time
    integer    创建时间
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
