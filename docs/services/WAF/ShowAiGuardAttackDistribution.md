# ShowAiGuardAttackDistribution

获取AI Guard整体攻击类型分布统计，展示每种攻击类型的数量和占比。
- 支持固定时间范围（今天、昨天、近7天、近30天）和自定义时间范围查询
- 数据包含内容合规检测和提示词注入攻击两大类
- 数据来源：ES统计日志中的api_detection_stat结构

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/overviews/attack/distribution`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    **参数解释：**
    应用ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --detect_type
    optional    string    query    **参数解释：**
    检测内容类型筛选，不传则查询全部类型
    **约束限制：**
    不涉及
    **取值范围：**
    - text: 文本检测
    - image: 图片检测
    **默认取值：**
    不涉及
  --from
    optional    integer    query    **参数解释：**
    开始时间，时间格式为毫秒时间戳
    **约束限制：**
    不涉及
    **取值范围：**
    1-9999999999999
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    每页返回的最大数据量，默认值为2000，最大限制为2000
    **约束限制：**
    最大2000
    **取值范围：**
    0-2000
    **默认取值：**
    2000
  --offset
    optional    integer    query    **参数解释：**
    分页偏移量，默认值为0
    **约束限制：**
    不涉及
    **取值范围：**
    >=0
    **默认取值：**
    0
  --to
    optional    integer    query    **参数解释：**
    截止时间，时间格式为毫秒时间戳，默认当天时间戳
    **约束限制：**
    不涉及
    **取值范围：**
    1-9999999999999
    **默认取值：**
    当天时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ShowAiGuardAttackDistribution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ShowAiGuardAttackDistribution --skeleton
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
    "detect_type": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "to": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ShowAiGuardAttackDistribution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  num
    integer    总命中数，数量等于下一级items的total的数量
  items.[N].key
    string    统计指标类型：
    - compliance_total_matched：内容合规检测命中次数
    - injection_total_matched：提示词注入攻击检测命中次数
  items.[N].num
    integer    该类型总命中次数
  items.[N].items.[N].key
    string    子类型标识：
    合规检测子类型：politics_matched, violent_matched, illegal_matched, hatespeech_matched, privatesensitive_matched, religion_matched, other_matched
    注入检测子类型：goal_hijacking_matched, prompt_leaking_matched, role_play_instruction_matched, unsafe_instruction_topic_matched, inquiry_with_unsafe_opinion_matched, reverse_exposure_matched, multi_step_instruction_matched, context_task_matched, opposition_response_matched, virtual_conversation_matched, do_anything_now_matched, code_injection_matched
  items.[N].items.[N].num
    integer    该子类型命中次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "key": "compliance_total_matched",
      "num": 300
    }
  ],
  "num": 500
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
### 错误响应示例（HTTP 429）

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
