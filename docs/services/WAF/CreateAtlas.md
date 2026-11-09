# CreateAtlas

创建图库（0=白库/豁免/可信样本，1=黑库/敏感/拦截样本）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/atlases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    图库名称，同project唯一
  --type
    required    integer    body    图库类型 0=白库（豁免/可信样本） / 1=黑库（敏感/拦截样本）
  --description
    optional    string    body    图库描述
```

## 请求示例

```bash
hcloud WAF CreateAtlas --cli-profile=profileName --project_id=value --name=value --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    图库ID
  name
    string    图库名称
  type
    integer    图库类型 0=白库（豁免/可信样本） / 1=黑库（敏感/拦截样本）
  description
    string    图库描述
  create_time
    integer    创建时间（毫秒）
  update_time
    integer    更新时间（毫秒）
  image_count
    integer    图库下已加入（status≥0）且未删除的图片数量；创建返回 0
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "description": "string",
  "id": "string",
  "image_count": 0,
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
  "type": 0,
  "update_time": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
