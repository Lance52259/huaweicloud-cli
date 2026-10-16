# CreateTrackerConfig

创建或更新资源记录器，只能存在一个资源记录器

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --agency_name
    required    string    body    IAM委托名称
  --selector.all_supported
    required    boolean    body    是否选择所有支持的资源
  --selector.resource_types.[N]
    required    array<string>    body    资源类型列表
  --channel.obs.bucket_name
    optional    string    body    OBS桶名称
  --channel.obs.bucket_prefix
    optional    string    body    OBS桶前缀
  --channel.obs.region_id
    optional    string    body    区域id
  --channel.smn.project_id
    optional    string    body    创建或更新资源记录器用户的项目id
  --channel.smn.region_id
    optional    string    body    SMN主题的区域id
  --channel.smn.topic_urn
    optional    string    body    SMN主题urn
  --retention_period_in_days
    optional    integer    body    存储历史信息的天数
```

## 请求示例

1. 执行 `hcloud Config CreateTrackerConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CreateTrackerConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "channel": {
      "obs": {
        "bucket_name": "value",
        "bucket_prefix": "value",
        "region_id": "value"
      },
      "smn": {
        "project_id": "value",
        "region_id": "value",
        "topic_urn": "value"
      }
    },
    "retention_period_in_days": 1,
    "selector": {
      "all_supported": true,
      "resource_types": [
        {}
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config CreateTrackerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
### 错误响应示例（HTTP 404）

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
