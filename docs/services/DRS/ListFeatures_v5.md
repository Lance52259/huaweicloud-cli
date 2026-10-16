# ListFeatures

根据参数不同，可查询所有特性开关的状态。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --site
    required    string    query    查询站点。取值：
    -hws: 华为云
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS ListFeatures/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListFeatures/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "site": "value"
  }
}
```

```bash
hcloud DRS ListFeatures/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  all_features.[N].name
    string    特性名称
  all_features.[N].status
    string    特性状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_features": [
    {
      "name": "drs_feature_upload_object",
      "status": "open"
    },
    {
      "name": "drs_feature_smn_no_limit",
      "status": "closed"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000009",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
