# ListGraphMetadatas

查询某个图下的元数据。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/metadatas/{{metadata_id}}`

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
hcloud GES ListGraphMetadatas/v1 --cli-profile=profileName --project_id=value --metadata_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  gesMetadata.labels.[N].name
    string    Label名称。
  gesMetadata.labels.[N].properties
    object    属性Map
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gesMetadata": {
    "labels": [
      {
        "name": "friends",
        "properties": null
      },
      {
        "name": "movie",
        "properties": [
          {
            "cardinality": "single",
            "dataType": "string",
            "name": "ChineseTitle"
          },
          {
            "cardinality": "single",
            "dataType": "int",
            "name": "Year"
          },
          {
            "cardinality": "set",
            "dataType": "string",
            "name": "Genres"
          }
        ]
      },
      {
        "name": "user",
        "properties": [
          {
            "cardinality": "single",
            "dataType": "string",
            "name": "ChineseTitle"
          },
          {
            "cardinality": "single",
            "dataType": "int",
            "name": "Year"
          },
          {
            "cardinality": "set",
            "dataType": "string",
            "name": "Genres"
          },
          {
            "cardinality": "single",
            "dataType": "enum",
            "name": "Gender",
            "typeName1": "F",
            "typeName2": "M",
            "typeNameCount": "2"
          },
          {
            "cardinality": "single",
            "dataType": "enum",
            "name": "Age",
            "typeName1": "Under 18",
            "typeName2": "18-24",
            "typeName3": "25-34",
            "typeName4": "35-44",
            "typeName5": "45-49",
            "typeName6": "50-55",
            "typeName7": "56+",
            "typeNameCount": "7"
          },
          {
            "cardinality": "single",
            "dataType": "string",
            "name": "Occupation"
          },
          {
            "cardinality": "single",
            "dataType": "char array",
            "maxDataSize": "12",
            "name": "Zip-code"
          }
        ]
      },
      {
        "name": "rate",
        "properties": [
          {
            "cardinality": "single",
            "dataType": "int",
            "name": "Score"
          },
          {
            "cardinality": "single",
            "dataType": "date",
            "name": "Datetime"
          }
        ]
      }
    ]
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errorCode": "GES.7006",
  "errorMessage": "The underlying graph engine has internal error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
