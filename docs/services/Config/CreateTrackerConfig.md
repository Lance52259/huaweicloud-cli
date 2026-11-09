# CreateTrackerConfig

创建或更新资源记录器，只能存在一个资源记录器

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --agency_name
    required    string    body    IAM委托名称
  --selector.all_supported
    required    boolean    body    是否选择所有支持的资源
  --selector.resource_types.[N]
    required    array<string>    body    资源类型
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

1. **获取操作参数JSON骨架**

执行 `hcloud Config CreateTrackerConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CreateTrackerConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "channel": {
      "obs": {
        "bucket_name": "string",
        "bucket_prefix": "string",
        "region_id": "string"
      },
      "smn": {
        "project_id": "string",
        "region_id": "string",
        "topic_urn": "string"
      }
    },
    "retention_period_in_days": 0,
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config CreateTrackerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
