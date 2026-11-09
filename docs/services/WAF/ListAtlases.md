# ListAtlases

查询图库列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/atlases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页条数，1~100，默认10
  --name
    optional    string    query    图库名称（模糊匹配）
  --offset
    optional    integer    query    分页偏移量，默认0
  --type
    optional    integer    query    图库类型 0=白库 / 1=黑库
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListAtlases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAtlases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListAtlases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].id
    string    图库ID
  items.[N].name
    string    图库名称
  items.[N].type
    integer    图库类型 0=白库（豁免/可信样本） / 1=黑库（敏感/拦截样本）
  items.[N].description
    string    图库描述
  items.[N].create_time
    integer    创建时间（毫秒）
  items.[N].update_time
    integer    更新时间（毫秒）
  items.[N].image_count
    integer    图库下已加入（status≥0）且未删除的图片数量；创建返回 0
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "total": 0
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
