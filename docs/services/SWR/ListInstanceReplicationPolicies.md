# ListInstanceReplicationPolicies

获取镜像同步策略列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/replication/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --name
    optional    string    query    名称，模糊查询
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    排序字段，支持created_at、updated_at、name，默认为created_at
  --order_type
    optional    string    query    排序方式，支持desc、asc，默认desc; 注意：order_type需要与order_column配合使用。
  --registry_id
    optional    integer    query    仓库ID
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceReplicationPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceReplicationPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "registry_id": 1
  }
}
```

```bash
hcloud SWR ListInstanceReplicationPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].id
    integer    策略ID
  policies.[N].name
    string    策略名称
  policies.[N].description
    string    策略描述
  policies.[N].src_registry.id
    integer    The registry ID.
  policies.[N].dest_registry.id
    integer    The registry ID.
  policies.[N].dest_namespace
    string    目标命名空间名，默认为空值
  policies.[N].filters.[N].type
    string    过滤类型，可选name，tag
  policies.[N].filters.[N].value
    string    过滤类型对应的正则表达式(type为name时，对应的是命名空间及制品仓库，例如library/**； type为tag时，对应的是制品版本，例如：**repo和**tag； 正则表达式有多个时，用英文逗号分隔，且在最外层加{}，如library/{test,test*,*test})
  policies.[N].repo_scope_mode
    string    repo过滤类型
  policies.[N].trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  policies.[N].trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  policies.[N].override
    boolean    是否覆盖
  policies.[N].enabled
    boolean    是否启用
  policies.[N].created_at
    string    创建时间
  policies.[N].updated_at
    string    更新时间
  total
    integer    同步策略总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "created_at": "2020-12-03T11:55:14.338485Z",
      "description": "",
      "dest_namespace": "",
      "dest_registry": {
        "id": 11
      },
      "enabled": true,
      "filters": [
        {
          "type": "name",
          "value": "root"
        },
        {
          "type": "tag",
          "value": "**"
        }
      ],
      "id": 20,
      "name": "asfdf",
      "override": true,
      "repo_scope_mode": "regular",
      "src_registry": {
        "id": 0
      },
      "trigger": {
        "trigger_settings": {
          "cron": ""
        },
        "type": "manual"
      },
      "updated_at": "2020-12-03T11:55:14.338485Z"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
