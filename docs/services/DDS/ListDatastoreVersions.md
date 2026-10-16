# ListDatastoreVersions

查询指定实例类型的数据库版本信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/datastores/{{datastore_name}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_name
    required    string    path    数据库版本类型。取值为“DDS-Community”。
```

## 请求示例

```bash
hcloud DDS ListDatastoreVersions --cli-profile=profileName --project_id=value --datastore_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N]
    array<string>    数据库版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    "3.2",
    "3.4",
    "4.0"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
