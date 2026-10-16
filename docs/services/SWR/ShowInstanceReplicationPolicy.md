# ShowInstanceReplicationPolicy

获取镜像同步策略详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/replication/policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --policy_id
    required    integer    path    策略ID
```

## 请求示例

```bash
hcloud SWR ShowInstanceReplicationPolicy --cli-profile=profileName --project_id=value --instance_id=value --policy_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    策略ID
  name
    string    策略名称
  description
    string    策略描述
  src_registry.id
    integer    The registry ID.
  dest_registry.id
    integer    The registry ID.
  dest_namespace
    string    目标命名空间名，默认为空值
  filters.[N].type
    string    过滤类型，可选name，tag
  filters.[N].value
    string    过滤类型对应的正则表达式(type为name时，对应的是命名空间及制品仓库，例如library/**； type为tag时，对应的是制品版本，例如：**repo和**tag； 正则表达式有多个时，用英文逗号分隔，且在最外层加{}，如library/{test,test*,*test})
  repo_scope_mode
    string    repo过滤类型
  trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  override
    boolean    是否覆盖
  enabled
    boolean    是否启用
  created_at
    string    创建时间
  updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
