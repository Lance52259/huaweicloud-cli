# UpdateInstanceReplicationPolicy

修改镜像同步策略

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/replication/policies/{{policy_id}}`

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
    required    integer    path    同步策略ID
  --enabled
    required    boolean    body    是否启用，默认为false
  --filters.[N].type
    required    string    body    过滤类型，可选name，tag
  --filters.[N].value
    required    string    body    过滤类型对应的正则表达式(type为name时，对应的是命名空间及制品仓库，例如library/**； type为tag时，对应的是制品版本，例如：**repo和**tag； 正则表达式有多个时，用英文逗号分隔，且在最外层加{}，如library/{test,test*,*test})
  --name
    required    string    body    策略名称, 1-256字符组成，只能包含英文大小写、数字、汉字、中划线和下划线。
  --repo_scope_mode
    required    string    body    repo的选择方式，regular，selection
  --trigger.type
    required    string    body    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  --description
    optional    string    body    策略描述
  --dest_namespace
    optional    string    body    目标命名空间名，默认为空值
  --dest_registry.id
    optional    integer    body    The registry ID.
  --override
    optional    boolean    body    是否覆盖，默认为false
  --src_registry.id
    optional    integer    body    The registry ID.
  --trigger.trigger_settings.cron
    optional    string    body    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
```

## 请求示例

1. 执行 `hcloud SWR UpdateInstanceReplicationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInstanceReplicationPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "dest_namespace": "value",
    "dest_registry": {
      "id": 1
    },
    "enabled": true,
    "filters": [
      {
        "type": "value",
        "value": "value"
      }
    ],
    "name": "value",
    "override": true,
    "repo_scope_mode": "value",
    "src_registry": {
      "id": 1
    },
    "trigger": {
      "trigger_settings": {
        "cron": "value"
      },
      "type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "policy_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInstanceReplicationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
