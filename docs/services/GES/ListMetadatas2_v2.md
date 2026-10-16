# ListMetadatas2

查询元数据列表。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/metadatas`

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
hcloud GES ListMetadatas2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schema_count
    integer    元数据返回个数。请求失败时，字段为空。
  schema_list.[N].id
    string    元数据 ID。
  schema_list.[N].name
    string    元数据名称。
  schema_list.[N].start_time
    string    元数据创建时间
  schema_list.[N].last_update_time
    string    元数据最后更新时间
  schema_list.[N].encrypted
    boolean    元数据是否加密
  schema_list.[N].master_key_name
    string    秘钥名称
  schema_list.[N].master_key_id
    string    秘钥id
  schema_list.[N].description
    string    元数据 描述。
  schema_list.[N].metadata_path
    string    元数据对应路径。
  schema_list.[N].status
    string    元数据是否可用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schema_count": 2,
  "schema_list": [
    {
      "description": "xxxxx",
      "encrypted": true,
      "id": "6634c50e-13aa-4395-8088-6b327f7da694",
      "last_update_time": "2022-01-21T10:13:31",
      "master_key_id": "106be30a-733d-45d0-84f3-1c5439381313",
      "master_key_name": "Autouse_No_Delete",
      "metadata_path": "devdata/schema_748e.xml",
      "name": "schema_748e",
      "start_time": "2022-01-21T10:13:31",
      "status": "200"
    },
    {
      "encrypted": false,
      "id": "6b74069d-3cf3-4cc0-9118-2478e23b87aa",
      "last_update_time": "2022-11-16T08:18:32",
      "metadata_path": "devdata/unionsdk/unionsdk_schema.xml",
      "name": "unionsdk_schema",
      "start_time": "2022-04-12T03:15:17",
      "status": "200"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
