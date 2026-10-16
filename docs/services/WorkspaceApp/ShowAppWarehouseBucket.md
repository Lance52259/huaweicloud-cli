# ShowAppWarehouseBucket

查询用户应用仓库桶

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-warehouse/bucket`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud WorkspaceApp ShowAppWarehouseBucket --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识。
  bucket_name
    string    桶名称
  is_user_create_bucket
    boolean    是否是用户自建桶
  update_time
    string    桶记录更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "my-bucket-name",
  "id": "439d64d37c8b495f97bc0d1662a36485",
  "is_user_create_bucket": true,
  "update_time": "2016-03-28T00:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
