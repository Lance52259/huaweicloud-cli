# ListSecretVersions

查询指定凭据下的版本列表信息。


- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secrets/{{secret_name}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_name
    required    string    path    凭据名称。
  --limit
    optional    integer    query    每页显示的条目数量。默认值50。
  --marker
    optional    string    query    分页参数，取值为上一页数据的最后一条记录的版本号。
```

## 请求示例

```bash
hcloud CSMS ListSecretVersions --cli-profile=profileName --project_id=value --secret_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_metadatas.[N].id
    string    凭据的版本号标识符，凭据对象下唯一。
  version_metadatas.[N].create_time
    integer    凭据版本创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  version_metadatas.[N].expire_time
    integer    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
  version_metadatas.[N].kms_key_id
    string    加密版本凭据值的KMS主密钥ID。
  version_metadatas.[N].secret_name
    string    凭据名称。
  version_metadatas.[N].version_stages.[N]
    array<string>    凭据版本在存入时需要被同时标记的版本状态。
  page_info.next_marker
    string    下一页查询地址（本页的末尾凭据名称，下一页起始凭据名称）。
  page_info.previous_marker
    string    本页的起始凭据名称，上一页末尾凭据名称。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "v10",
    "previous_marker": "v1"
  },
  "version_metadatas": [
    {
      "create_time": 1581507580000,
      "id": "v1",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "secret_name": "secret-name-demo",
      "version_stages": [
        "SYSCURRENT"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
