# ListMetadatas

查询元数据列表。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/metadatas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页资源数量的最大值，默认为10。
  --offset
    optional    integer    query    本次请求的起始位置，默认为0。
```

## 请求示例

```bash
hcloud GES ListMetadatas/v1 --cli-profile=profileName --project_id=value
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
  schemaCount
    integer    元数据返回个数。请求失败时，字段为空。
  schemaList.[N].id
    string    元数据 ID。
  schemaList.[N].name
    string    元数据名称。
  schemaList.[N].description
    string    元数据 描述。
  schemaList.[N].status
    string    元数据是否可用。
  schemaList.[N].metadataPath
    string    元数据对应路径。
  schemaList.[N].createTimestamp
    string    元数据创建时间戳。
  schemaList.[N].lastUpdateTimestamp
    string    元数据最后更新时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schemaCount": 1,
  "schemaList": [
    {
      "description": "",
      "id": "ff7dddc4-6402-43d7-9aed-c5ec677b47fa",
      "lastUpdateTime": "2018-07-23T02:59:41",
      "metadataPath": "ges-graphs/demo_movie/schema.xml",
      "name": "schema_demo",
      "startTime": "2018-07-23T02:59:41",
      "status": "200"
    }
  ]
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
