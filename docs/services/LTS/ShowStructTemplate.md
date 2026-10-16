# ShowStructTemplate

该接口用于查询指定日志流下的结构化配置内容。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/lts/struct/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --logGroupId
    required    string    query    日志组ID
  --logStreamId
    required    string    query    日志流ID
```

## 请求示例

```bash
hcloud LTS ShowStructTemplate --cli-profile=profileName --project_id=value --logGroupId=value --logStreamId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_info
    object    kafka信息
  cluster_info.cluster_name
    string    测试
  cluster_info.kafka_bootstrap_servers
    string    测试
  cluster_info.kafka_ssl_enable
    boolean    测试
  custom_time_info
    string    **参数解释：**
    结构化配置的自定义时间相关参数。
    **取值范围：**
    不涉及。
  custom_time_info.enable
    boolean    **参数解释：**
    是否开启自定义时间字段。
    **取值范围：**
    - true
    - fasle
  custom_time_info.key
    string    **参数解释：**
    从demoField中选取的作为日志系统时间的字段名称。
    **取值范围：**
    不涉及。
  custom_time_info.time_format
    string    **参数解释：**
    用于解析字段为时间类型的时间格式参数。
    **取值范围：**
    不涉及。
  custom_time_info.value
    string    **参数解释：**
    从demoField中选取的作为日志系统时间的字段内容示例。
    **取值范围：**
    不涉及。
  demoFields
    array    结构化字段
  demoFields.content
    string    字段内容
  demoFields.fieldName
    string    字段名称
  demoFields.index
    integer    序号
  demoFields.isAnalysis
    boolean    结构化方式
  demoFields.type
    string    字段数据类型
  demoLabel
    string    测试
  demoLog
    string    示例日志
  id
    string    id
  logGroupId
    string    日志组ID
  logStreamId
    string    日志流ID
  projectId
    string    项目ID
  regex
    string    为了兼容前台数据格式
  rule
    object    结构化方式
  rule.param
    string    测试
  rule.type
    string    结构化类型
  tagFields
    array    关键词详细信息
  tagFields.content
    string    内容
  tagFields.fieldName
    string    字段名称
  tagFields.index
    integer    字段名称
  tagFields.isAnalysis
    boolean    是否解析
  tagFields.type
    string    字段类型
  templateName
    string    测试
  uploadOriginalLog
    boolean    **参数解释：**
    是否上传原始日志。
    **取值范围：**
    - true
    - fasle
  uploadParseFailedLog
    boolean    **参数解释：**
    是否将解析失败的原始上传到指定系统字段日志。
    **取值范围：**
    - true
    - fasle
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_info": {
    "cluster_name": "string",
    "kafka_bootstrap_servers": "string",
    "kafka_ssl_enable": true
  },
  "custom_time_info": {
    "enable": true,
    "key": "string",
    "time_format": "string",
    "value": "string"
  },
  "demoFields": [
    {
      "content": "string",
      "fieldName": "string",
      "index": 0,
      "isAnalysis": true,
      "type": "string"
    }
  ],
  "demoLabel": "string",
  "demoLog": "string",
  "id": "string",
  "logGroupId": "string",
  "logStreamId": "string",
  "projectId": "string",
  "regex": "string",
  "rule": {
    "param": "string",
    "type": "json"
  },
  "tagFields": [
    {
      "content": "string",
      "fieldName": "string",
      "index": 0,
      "isAnalysis": true,
      "type": "string"
    }
  ],
  "templateName": "string",
  "uploadOriginalLog": true,
  "uploadParseFailedLog": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SVCSTG.ALS.200203",
  "error_msg": "add or update exception"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0003",
  "error_msg": "parse_token_failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
