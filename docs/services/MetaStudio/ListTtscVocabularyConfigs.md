# ListTtscVocabularyConfigs

该接口用于获取TTS租户级自定义读法配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ttsc/vocabulary-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    string    query    资产id
  --end_time
    optional    string    query    结束时间。格式遵循：RFC 3339 如"2021-01-10T10:43:17Z"。
  --group_id
    optional    string    query    分组id
  --is_vocabulary_config_enable
    optional    string    query    是否应用词表配置，从周边服务传递
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --search_key
    optional    string    query    搜索条件
  --start_time
    optional    string    query    起始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  --tts_service_name
    optional    string    query    声音模型名称
  --type
    optional    string    query    自定义读法类型。
    - CHINESE_G2P：拼音
    - PHONETIC_SYMBOL：音标
    - CONTINUUM：连读
    - ALIAS：别名
    - SAY_AS：数字英文读法
```

## 请求示例

1. 执行 `hcloud MetaStudio ListTtscVocabularyConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListTtscVocabularyConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "end_time": "value",
    "group_id": "value",
    "is_vocabulary_config_enable": "value",
    "limit": 1,
    "offset": 1,
    "search_key": "value",
    "start_time": "value",
    "tts_service_name": "value",
    "type": "value"
  }
}
```

```bash
hcloud MetaStudio ListTtscVocabularyConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数。
  data.[N].id
    string    id
  data.[N].key
    string    原始词
  data.[N].value
    string    设置的自定义读法
  data.[N].type
    string    TTSS支持配置的词表类型
    - CHINESE_G2P：拼音
    - PHONETIC_SYMBOL：音标
    - CONTINUUM：连读
    - ALIAS：别名
    - SAY_AS：数字英文读法
  data.[N].group_id
    string    分组id
  data.[N].create_time
    string    创建时间。
  data.[N].update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "id": "90247b5e90247b5e90247b5e11111111",
      "key": "同行",
      "value": "tong2 xing2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
