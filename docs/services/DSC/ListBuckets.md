# ListBuckets

查询数据资产扫描授权列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/asset/obs/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --added
    optional    boolean    query    已授权
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
```

## 请求示例

```bash
hcloud DSC ListBuckets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  buckets.[N].asset_name
    string    资产名称
  buckets.[N].bucket_location
    string    桶位置
  buckets.[N].bucket_name
    string    桶名称
  buckets.[N].bucket_policy
    string    桶策略
  buckets.[N].create_time
    integer    创建时间
  buckets.[N].deleted
    boolean    是否被删除
  buckets.[N].id
    string    桶ID
  buckets.[N].is_deleted
    boolean    是否被删除
  total
    integer    OBS桶总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "buckets": [
    {
      "bucket_location": "xxxx",
      "bucket_name": "xxxx",
      "create_time": 1667379757698,
      "is_deleted": false
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
