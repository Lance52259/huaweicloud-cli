# UpdateL7policies

更新转发策略

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy_id
    required    string    path    待更新的转发策略id
  --l7policy.admin_state_up
    optional    boolean    body    转发策略的管理状态；该字段为预留字段，暂未启用。默认为true。
  --l7policy.description
    optional    string    body    转发策略额描述信息
  --l7policy.name
    optional    string    body    转发策略名称
  --l7policy.redirect_listener_id
    optional    string    body    转发到的listener的ID，当action为REDIRECT_TO_LISTENER时生效。当action为REDIRECT_TO_LISTENER时必选
  --l7policy.redirect_pool_id
    optional    string    body    转发到pool的ID。当action为REDIRECT_TO_POOL时生效。使用说明：redirect_pool不能是listener的default_pool，不能已经被其他listener的l7policy所使用。当action为REDIRECT_TO_LISTENER时，不可指定。不允许更新为空。
```

## 请求示例

1. 执行 `hcloud ELB UpdateL7policies/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateL7policies/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "l7policy": {
      "admin_state_up": true,
      "description": "value",
      "name": "value",
      "redirect_listener_id": "value",
      "redirect_pool_id": "value"
    }
  },
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateL7policies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  l7policy.id
    string    转发策略ID
  l7policy.name
    string    转发策略名称
  l7policy.rules.[N].id
    string    资源ID
  l7policy.action
    string    转发策略的转发动作；取值：REDIRECT_TO_POOL：转发到后端云服务器组；REDIRECT_TO_LISTENER：重定向到监听器
  l7policy.provisioning_status
    string    健康检查的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  l7policy.tenant_id
    string    转发策略所在的项目ID。
  l7policy.project_id
    string    转发策略所在的项目ID。
  l7policy.admin_state_up
    boolean    转发策略的管理状态；该字段为预留字段，暂未启用。默认为true。
  l7policy.description
    string    转发策略额描述信息
  l7policy.listener_id
    string    转发策略对应的监听器ID
  l7policy.redirect_pool_id
    string    转发到pool的ID。转发到pool的ID。当action为REDIRECT_TO_POOL时生效。
  l7policy.redirect_listener_id
    string    转发到的listener的ID，当action为REDIRECT_TO_LISTENER时生效。
  l7policy.redirect_url
    string    转发到的url。该字段未启用。
  l7policy.position
    integer    转发策略的优先级，从1递增，最高100。该字段为预留字段，暂未启用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_POOL",
    "admin_state_up": true,
    "description": "",
    "id": "5ae0e1e7-5f0f-47a1-b39f-5d4c428a1586",
    "listener_id": "26058b64-6185-4e06-874e-4bd68b7633d0",
    "name": "test",
    "position": 2,
    "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "redirect_pool_id": "431a03eb-81bb-408e-ae37-7ce19023692b",
    "redirect_url": null,
    "rules": [
      {
        "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3"
      },
      {
        "id": "f02b3bca-69d2-4335-a3fa-a8054e996213"
      }
    ],
    "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
