# ShowVocabularies

查询用户所有热词表列表。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asr/vocabularies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    页码偏移量，表示从此页码偏移量开始查询，offset大于等于0。
  --name
    optional    string    body    热词表的表名，用于筛选热词表表名。
```

## 请求示例

```bash
hcloud SIS ShowVocabularies --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    热词表数。
  result.[N].vocabulary_id
    string    热词表ID。
  result.[N].name
    string    热词表名。
  result.[N].language
    string    热词表语言类型。
  result.[N].description
    string    热词表描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "result": [
    {
      "desc": "no desc",
      "language": "chinese_mandarin",
      "name": "weather",
      "vocabulary_id": "5F85A74C-BED9-4a15-B66E-039251D877D6"
    },
    {
      "desc": "no desc",
      "language": "chinese_mandarin",
      "name": "war",
      "vocabulary_id": "50875954-7328-42ab-B236-B3EC6E22207A"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.0201",
  "error_msg": "***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
