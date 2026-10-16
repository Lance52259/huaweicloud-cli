# ListSfsTurbos

获取sfs-turbo资源列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/sfs-turbos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
```

## 请求示例

```bash
hcloud eiHealth ListSfsTurbos/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sfs_turbos.[N].id
    string    sfs-turbo资源ID。
  sfs_turbos.[N].name
    string    sfs-turbo资源名称。
  sfs_turbos.[N].status
    string    sfs-turbo资源状态。
  sfs_turbos.[N].type
    string    sfs-turbo资源类型。
  sfs_turbos.[N].space
    string    sfs-turbo资源容量，单位GB。
  count
    integer    sfs-turbo资源总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "sfs_turbos": [
    {
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "name": "sfs-turbo-e1d5",
      "status": "Available"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
