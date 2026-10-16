# CollectResourceSummary

Returns a summary of Resources

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/resource-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --ep_id.[N]
    optional    array<string>    query    企业项目ID列表
  --name
    optional    string    query    资源名称
  --project_id.[N]
    optional    array<string>    query    项目ID
  --region_id.[N]
    optional    array<string>    query    区域ID列表
  --tag
    optional    object    query    标签
  --type.[N]
    optional    array<string>    query    资源类型（provider.type）
```

## 请求示例

1. 执行 `hcloud Config CollectResourceSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CollectResourceSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id.[N]": [
      "value1"
    ],
    "name": "value",
    "project_id.[N]": [
      "value1"
    ],
    "region_id.[N]": [
      "value1"
    ],
    "tag": "value",
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Config CollectResourceSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider
    string    云服务名称
  types
    array    资源类型列表
  types.regions
    array    区域列表
  types.regions.count
    integer    该资源类型在当前区域的数量
  types.regions.region_id
    string    区域id
  types.type
    string    资源类型名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "provider": "string",
    "types": [
      {
        "regions": [
          {
            "count": 0,
            "region_id": "string"
          }
        ],
        "type": "string"
      }
    ]
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
