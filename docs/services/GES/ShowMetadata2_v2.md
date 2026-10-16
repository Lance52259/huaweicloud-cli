# ShowMetadata2

查询某个元数据。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/metadatas/{{metadata_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metadata_id
    required    string    path    元数据ID。
```

## 请求示例

```bash
hcloud GES ShowMetadata2/v2 --cli-profile=profileName --project_id=value --metadata_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  encrypted
    boolean    元数据是否加密
  master_key_name
    string    秘钥名称
  master_key_id
    string    秘钥id
  ges_metadata.labels.[N].name
    string    Label名称。
  ges_metadata.labels.[N].properties.[N].{*}
    string    属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "encrypted": false,
  "ges_metadata": {
    "labels": [
      {
        "name": "friends"
      },
      {
        "name": "movie",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "ChineseTitle"
          },
          {
            "cardinality": "single",
            "data_type": "int",
            "name": "Year"
          },
          {
            "cardinality": "set",
            "data_type": "string",
            "name": "Genres"
          }
        ]
      },
      {
        "name": "user",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "ChineseName"
          },
          {
            "cardinality": "single",
            "data_type": "enum",
            "name": "Gender",
            "type_name1": "F",
            "type_name2": "M",
            "type_name_count": "2"
          },
          {
            "cardinality": "single",
            "data_type": "enum",
            "name": "Age",
            "type_name1": "Under 18",
            "type_name2": "18-24",
            "type_name3": "25-34",
            "type_name4": "35-44",
            "type_name5": "45-49",
            "type_name6": "50-55",
            "type_name7": "56+",
            "type_name_count": "7"
          },
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "Occupation"
          },
          {
            "cardinality": "single",
            "data_type": "char array",
            "max_data_size": "12",
            "name": "Zip-code"
          }
        ]
      },
      {
        "name": "rate",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "int",
            "name": "Score"
          },
          {
            "cardinality": "single",
            "data_type": "date",
            "name": "Datetime"
          }
        ]
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.2067",
  "error_msg": "6b74069d-3cf3-4cc0-9118-2478e23b87a does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
