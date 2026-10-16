# CreateLogStreamIndex

向指定流创建索引

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/stream/{{stream_id}}/index/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    '项目ID，账号ID，日志组ID、日志流ID，获取方式请参见：获取项目ID，获取账号ID，日志组ID、日志流ID'
  --stream_id
    required    string    path    '项目ID，账号ID，日志组ID、日志流ID，获取方式请参见：获取项目ID，获取账号ID，日志组ID、日志流ID'
  --fullTextIndex.caseSensitive
    required    boolean    body    是否大小写敏感
  --fullTextIndex.enable
    required    boolean    body    是否开启全文索引
  --fullTextIndex.includeChinese
    required    boolean    body    是否包含中文
  --fullTextIndex.tokenizer
    required    string    body    自定义分词符
  --logStreamId
    required    string    body    日志流id
  --fastAnalysisSampleCount
    optional    integer    body    **参数解释：**
    快速分析采样日志条数。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值：100000
    最大值：10000000
    **默认取值：**
    100000
  --fields.[N].ascii.[N]
    optional    array<string>    body    特殊分词符
  --fields.[N].caseSensitive
    optional    boolean    body    是否大小写敏感
  --fields.[N].fieldAnalysisAlias
    optional    string    body    **参数解释：**
    别名，设置别名后，只支持使用别名进行SQL搜索分析，不支持使用别名进行关键字搜索。
    **约束限制：**
     不涉及。
    **取值范围：**
    长度不能大于256。
    **默认取值：**
    不涉及。
  --fields.[N].fieldName
    optional    string    body    字段名称
  --fields.[N].fieldType
    optional    string    body    字段类型
  --fields.[N].includeChinese
    optional    boolean    body    是否包含中文
  --fields.[N].ltsSubFieldsInfoList.[N].fieldAnalysisAlias
    optional    string    body    **参数解释：**
    别名，设置别名后，只支持使用别名进行SQL搜索分析，不支持使用别名进行关键字搜索。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能大于256。
    **默认取值：**
    不涉及。
  --fields.[N].ltsSubFieldsInfoList.[N].fieldName
    optional    string    body    字段名称
  --fields.[N].ltsSubFieldsInfoList.[N].fieldType
    optional    string    body    字段类型
  --fields.[N].ltsSubFieldsInfoList.[N].quickAnalysis
    optional    boolean    body    是否快速分析
  --fields.[N].quickAnalysis
    optional    boolean    body    是否快速分析
  --fields.[N].tokenizer
    optional    string    body    分词符
  --fullTextIndex.ascii.[N]
    optional    array<string>    body    特殊分词符
  --sqlAnalysisEnable
    optional    boolean    body    是否开启可视化
```

## 请求示例

1. 执行 `hcloud LTS CreateLogStreamIndex --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateLogStreamIndex --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "fastAnalysisSampleCount": 1,
    "fields": [
      {
        "ascii": [
          {}
        ],
        "caseSensitive": true,
        "fieldAnalysisAlias": "value",
        "fieldName": "value",
        "fieldType": "value",
        "includeChinese": true,
        "ltsSubFieldsInfoList": [
          {
            "fieldAnalysisAlias": "value",
            "fieldName": "value",
            "fieldType": "value",
            "quickAnalysis": true
          }
        ],
        "quickAnalysis": true,
        "tokenizer": "value"
      }
    ],
    "fullTextIndex": {
      "ascii": [
        {}
      ],
      "caseSensitive": true,
      "enable": true,
      "includeChinese": true,
      "tokenizer": "value"
    },
    "logStreamId": "value",
    "sqlAnalysisEnable": true
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  }
}
```

```bash
hcloud LTS CreateLogStreamIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG.ALS.200200",
  "errorMessage": "add or update indexConfig successfully",
  "isQueryComplete": true,
  "result": "493d04ce-5130-4b07-88be-c5ae3b50bccb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "SVCSTG.ALS.200201",
  "errorMessage": "IndexConfigInfo check failed.",
  "isQueryComplete": true
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIGW.0301",
  "error_msg": "Incorrect IAM authentication information: decrypt token fail",
  "request_id": "b16cc9d789f34cd5196d8df065341788"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": null,
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error",
  "highLightFields": {},
  "isQueryComplete": true,
  "result": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
