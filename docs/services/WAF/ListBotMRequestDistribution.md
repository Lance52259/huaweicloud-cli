# ListBotMRequestDistribution

查询BotM中bot的请求分布

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/overviews/bot-manager/bot-request-distribution`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    结束时间
  --start_time
    required    integer    query    开始时间
  --domains
    optional    array<string>    query    域名,要查询域名名称列表，hosts和domains二选一，都有值的话以hosts为准
  --enterprise_project_id
    optional    string    query    企业项目Id
  --hosts
    optional    array<string>    query    域名
  --region
    optional    string    query    区域
  --site
    optional    string    query    站点
  --tenant_id
    optional    string    query    租户Id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListBotMRequestDistribution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListBotMRequestDistribution --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domains": [
      "value1"
    ],
    "end_time": 1,
    "enterprise_project_id": "value",
    "hosts": [
      "value1"
    ],
    "region": "value",
    "site": "value",
    "start_time": 1,
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListBotMRequestDistribution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  normal_bucket.count
    integer    **参数解释：**
    正常请求总数
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  bot_classification_bucket.total
    integer    **参数解释：**
    bot请求的总数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  bot_classification_bucket.items.[N].key
    string    **参数解释：**
    统计键（如bot类型、域名等）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  bot_classification_bucket.items.[N].count
    integer    **参数解释：**
    该键对应的命中请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  action_bucket.total
    integer    **参数解释：**
    处置动作的总数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  action_bucket.items.[N].key
    string    **参数解释：**
    统计键（如bot类型、域名等）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  action_bucket.items.[N].count
    integer    **参数解释：**
    该键对应的命中请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_bucket": {
    "items": [
      {
        "count": 0,
        "key": "pass"
      },
      {
        "count": 0,
        "key": "log"
      },
      {
        "count": 0,
        "key": "js_challenge"
      },
      {
        "count": 0,
        "key": "advanced_captcha"
      },
      {
        "count": 0,
        "key": "block"
      }
    ],
    "total": 0
  },
  "bot_classification_bucket": {
    "items": [
      {
        "count": 0,
        "key": "1"
      },
      {
        "count": 0,
        "key": "2"
      },
      {
        "count": 0,
        "key": "3"
      },
      {
        "count": 0,
        "key": "4"
      }
    ],
    "total": 0
  },
  "normal_bucket": {
    "count": 0
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
