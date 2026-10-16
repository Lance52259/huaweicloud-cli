# ListOpsModelTuningTasksByTags

根据标签查询模型优化任务列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/model-tuning-tasks/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    查询记录数，表示单页返回的最大任务数，单位：条。
    **约束限制：**
    不涉及
    
    **取值范围：**
    1到1000的正整数。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --
    optional    object    body    -
  --matches.[N].key
    optional    string    body    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  --matches.[N].value
    optional    string    body    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    key不能为空或者空字符串，不能为空格。
    **取值范围：**
    最大长度128个unicode字符。 
    **默认取值：**
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    标签值列表。
    **约束限制：**
    如果values为空列表，则表示查询任意value。value之间为或的关系。
    **取值范围：**
    数组长度0-20，每个值最大长度255个unicode字符。
    **默认取值：**
    不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释：**
    是否查询所有不带标签的资源。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：查询所有不带标签的资源，此时忽略 “tags”字段；
    - false：返回所有资源或按“tags”、“matches”等条件过滤。
    **默认取值：**
    false。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsModelTuningTasksByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsModelTuningTasksByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud AgentArts ListOpsModelTuningTasksByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    非负整数。
  resources.[N].resource_id
    string    **参数解释：**
    资源实例ID。
    **取值范围：**
    无。
  resources.[N].resource_name
    string    **参数解释：**
    资源实例名称。
    **取值范围：**
    无。
  resources.[N].tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  resources.[N].tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  resources.[N].resource_detail
    object    **参数解释：**
    资源详情，资源对象用于扩展。默认为空。
    **取值范围：**
    不涉及。
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
