# ListAllOpsModelTuningTaskTags

查询账号下所有模型优化任务标签列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/model-tuning-tasks/tags`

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
    索引位置偏移量，用于指定从第几条记录开始返回，单位：条（记录数）。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    大于等于0的整数。
    
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud AgentArts ListAllOpsModelTuningTaskTags --cli-profile=profileName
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
  tags.[N].key
    string    **参数解释：**
    标签键。
    **约束限制：**
    key不能为空或者空字符串，不能为空格。
    **取值范围：**
    最大长度128个unicode字符。 
    **默认取值：**
    不涉及。
  tags.[N].values.[N]
    array<string>    **参数解释：**
    标签值列表。
    **约束限制：**
    如果values为空列表，则表示查询任意value。value之间为或的关系。
    **取值范围：**
    数组长度0-20，每个值最大长度255个unicode字符。
    **默认取值：**
    不涉及。
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "string"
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
