# CollectAllResourcesSummary

查询当前帐号的资源概览，需要当前用户有rc::listResourceSummary权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/all-resources/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ep_id.[N]
    optional    array<string>    query    企业项目ID列表
  --name
    optional    string    query    资源名称
  --project_id.[N]
    optional    array<string>    query    项目ID
  --region_id.[N]
    optional    array<string>    query    区域ID列表
  --tags.[N]
    optional    array<string>    query    标签列表
  --type.[N]
    optional    array<string>    query    资源类型（provider.type）
```

## 请求示例

1. 执行 `hcloud RC CollectAllResourcesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC CollectAllResourcesSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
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
    "tags.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud RC CollectAllResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "provider": "obs",
    "types": [
      {
        "regions": [
          {
            "count": 5,
            "region_id": "regionid1"
          }
        ],
        "type": "buckets"
      }
    ]
  },
  {
    "provider": "ecs",
    "types": [
      {
        "regions": [
          {
            "count": 1,
            "region_id": "regionid2"
          }
        ],
        "type": "cloudservers"
      }
    ]
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
