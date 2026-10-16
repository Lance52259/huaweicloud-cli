# AddBuckets

添加数据资产扫描授权

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/asset/obs/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    资产类型
  --buckets.[N].asset_name
    optional    string    body    资产名称
  --buckets.[N].bucket_name
    optional    string    body    桶名称
  --buckets.[N].bucket_policy
    optional    string    body    桶策略
  --buckets.[N].location
    optional    string    body    桶位置
```

## 请求示例

1. 执行 `hcloud DSC AddBuckets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC AddBuckets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "buckets": [
      {
        "asset_name": "value",
        "bucket_name": "value",
        "bucket_policy": "value",
        "location": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": "value"
  }
}
```

```bash
hcloud DSC AddBuckets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    返回消息
  status
    string    返回状态，如'200','400'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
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
