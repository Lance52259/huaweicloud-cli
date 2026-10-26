# ShowAiGuardRequestTimeline

获取AI Guard请求时间线数据，展示不同时间段的检测请求次数和防护类型分布。
- 支持固定时间范围（今天、昨天、近7天、近30天）和自定义时间范围查询
- 时间线数据支持实时粒度（按小时/分钟聚合）
- 数据来源：ES统计日志中的api_detection_stat结构

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/overviews/request/timeline`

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
    0-9999999999999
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
    0-9999999999999
    **默认取值：**
    当天时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ShowAiGuardRequestTimeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ShowAiGuardRequestTimeline --skeleton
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
hcloud WAF ShowAiGuardRequestTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].key
    string    统计指标类型：
    - api_detection_requests：检测请求数量
    - total_matched：命中规则的请求数量
  [N].timeline.[N].time
    integer    时间点（毫秒时间戳），代表以该时间点截止的5分钟内的统计数据
  [N].timeline.[N].num
    integer    数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "key": "api_detection_requests",
    "timeline": [
      {
        "num": 120,
        "time": 1719504000000
      }
    ]
  }
]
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
