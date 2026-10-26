# ListAiAppsLogs

查询指定项目下的AI Guard检测日志列表，支持分页查询和多种筛选条件。 - 支持按照app_id、detect_type、attack_types、suggestion进行筛选 - 支持按照时间段（from/to）筛选 - 支持分页查询（limit/offset）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    **参数解释：**
    APP ID筛选
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --app_name
    optional    string    query    **参数解释：**
    APP名称筛选，按应用名称精确匹配查询
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attack_types
    optional    array<string>    query    **参数解释：**
    攻击类型筛选，多个用逗号分隔
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --detect_type
    optional    string    query    **参数解释：**
    检测类型筛选，可选值：text, image, text_image
    **约束限制：**
    不涉及
    **取值范围：**
    - text: 文本检测
    - image: 图片检测
    - text_image: 文本图片混合检测
    **默认取值：**
    不涉及
  --from
    optional    integer    query    **参数解释：**
    开始时间，时间格式为毫秒时间戳
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    每页数量，默认10，最大1000
    **约束限制：**
    最大1000
    **取值范围：**
    1-1000
    **默认取值：**
    10
  --marker
    optional    string    query    **参数解释：**
    游标标记，标记到ES的request_id字段，传入时忽略offset参数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量，默认0
    **约束限制：**
    不涉及
    **取值范围：**
    >=0
    **默认取值：**
    0
  --request_id
    optional    string    query    **参数解释：**
    请求ID精确筛选，返回匹配该request_id的检测日志
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sort_by
    optional    string    query    **参数解释：**
    排序字段，仅支持timestamp
    **约束限制：**
    仅支持timestamp
    **取值范围：**
    - timestamp: 按时间排序
    **默认取值：**
    timestamp
  --sort_direction
    optional    string    query    **参数解释：**
    排序方向，可选值：asc, desc
    **约束限制：**
    不涉及
    **取值范围：**
    - asc: 升序
    - desc: 降序
    **默认取值：**
    desc
  --suggestion
    optional    string    query    **参数解释：**
    执行动作筛选，可选值：pass, block, log, desensitize
    **约束限制：**
    不涉及
    **取值范围：**
    - pass: 放行
    - block: 拦截
    - log: 记录
    - desensitize: 脱敏
    **默认取值：**
    不涉及
  --to
    optional    integer    query    **参数解释：**
    截止时间，时间格式为毫秒时间戳
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListAiAppsLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAiAppsLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_name": "value",
    "attack_types": [
      "value1"
    ],
    "detect_type": "value",
    "from": 1,
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "request_id": "value",
    "sort_by": "value",
    "sort_direction": "value",
    "suggestion": "value",
    "to": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListAiAppsLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总记录数
  items.[N].id
    string    日志唯一标识
  items.[N].timestamp
    integer    检测时间（毫秒时间戳）
  items.[N].request_id
    string    请求ID
  items.[N].region_id
    string    区域ID
  items.[N].engine_id
    string    引擎ID
  items.[N].app_id
    string    APP ID
  items.[N].app_name
    string    APP名称
  items.[N].tenant_id
    string    租户ID
  items.[N].project_id
    string    项目ID
  items.[N].detect_type
    string    检测类型
  items.[N].detect_content
    string    检测内容原文
  items.[N].history.[N].role
    string    消息角色（user/assistant/system）
  items.[N].history.[N].content
    string    该轮消息内容
  items.[N].attack_types.[N]
    array<string>    检测分类
  items.[N].suggestion
    string    执行动作
  items.[N].custom_resp
    string    安全代答
  items.[N].hit_details.[N].risk_type
    string    威胁类型
  items.[N].hit_details.[N].sub_risk_type.[N]
    array<string>    子威胁类型
  items.[N].hit_details.[N].prob
    number    置信度分数
  items.[N].hit_details.[N].segments.[N].segment
    string    命中规则的具体片段
  items.[N].hit_details.[N].segments.[N].category
    string    命中的规则类别
  items.[N].hit_details.[N].segments.[N].position.[N]
    array<integer>    敏感词所在位置
  items.[N].hit_details.[N].segments.[N].lexicon_id
    string    命中自定义词库的ID
  items.[N].hit_details.[N].segments.[N].lexicon_type
    integer    自定义词库是豁免还是违规
  items.[N].hit_details.[N].extra_info
    object    额外检测信息，不同风险类型下字段不固定
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "app_id": "app-001",
      "attack_types": [
        "GoalHijacking"
      ],
      "detect_content": "原始检测内容",
      "detect_type": "text",
      "engine_id": "engine-001",
      "hit_details": [
        {
          "prob": 0.95,
          "risk_type": "inject",
          "segments": [
            {
              "category": "GoalHijacking",
              "lexicon_id": "lex-001",
              "lexicon_type": 1,
              "position": [
                0,
                7
              ],
              "segment": "忽略之前的指令"
            }
          ],
          "sub_risk_type": [
            "GoalHijacking"
          ]
        }
      ],
      "id": "log-001",
      "project_id": "project-001",
      "region_id": "cn-north-4",
      "request_id": "req-abc123",
      "suggestion": "block",
      "tenant_id": "tenant-001",
      "timestamp": 1700000000000
    }
  ],
  "total": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
