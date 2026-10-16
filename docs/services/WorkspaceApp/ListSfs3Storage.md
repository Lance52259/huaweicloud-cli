# ListSfs3Storage

查询SFS3.0存储。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/persistent-storages/actions/list-sfs-storages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --name
    optional    string    query    查询名称,模糊匹配。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

```bash
hcloud WorkspaceApp ListSfs3Storage --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].name
    string    文件系统名称。
  items.[N].location
    string    挂载地址。
  items.[N].usage
    string    存储使用量(Byte)。
  items.[N].create_time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2024-12-25T12:19:03.229Z",
      "location": "https://sfs-tmp.****.huawei.com:/sfs-tmp",
      "name": "user-file-persistent",
      "usage": 1024
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
