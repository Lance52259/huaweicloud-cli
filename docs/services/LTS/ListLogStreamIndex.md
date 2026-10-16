# ListLogStreamIndex

查询日志流索引。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/groups/{{group_id}}/stream/{{stream_id}}/index/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    日志组ID，获取方式请参见：[获取项目ID，获取账号ID，日志组ID、日志流ID](lts_api_0006.xml)
  --stream_id
    required    string    path    日志流ID，获取方式请参见：[获取项目ID，获取账号ID，日志组ID、日志流ID](lts_api_0006.xml)
```

## 请求示例

```bash
hcloud LTS ListLogStreamIndex --cli-profile=profileName --project_id=value --group_id=value --stream_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fields": [
    {
      "ascii": [],
      "caseSensitive": false,
      "fieldName": "field1",
      "fieldType": "string",
      "includeChinese": true,
      "ltsSubFieldsInfoList": null,
      "quickAnalysis": true,
      "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\\\?\\n\\t\\r"
    },
    {
      "ascii": [],
      "caseSensitive": false,
      "fieldName": "field2",
      "fieldType": "string",
      "includeChinese": true,
      "ltsSubFieldsInfoList": null,
      "quickAnalysis": true,
      "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\\\?\\n\\t\\r"
    }
  ],
  "fullTextIndex": {
    "ascii": [],
    "caseSensitive": true,
    "enable": true,
    "includeChinese": false,
    "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\n\\t\\r"
  },
  "logStreamId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "SVCSTG.ALS.200201",
  "errorMessage": "Query Param is error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0102",
  "error_msg": "Query empty."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
