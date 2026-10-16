# ListL7policies

查询转发策略。支持过滤查询和分页查询。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/l7policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    query    转发策略的匹配动作。
    取值范围：REDIRECT_TO_POOL：将匹配的流量转发到redirect_pool_id指定的后端云服务器组上；REDIRECT_TO_LISTENER：将listener_id指定的HTTP监听器的流量重定向到redirect_listener_id指定的TERMINATED_HTTPS监听器上。
  --admin_state_up
    optional    boolean    query    转发策略的管理状态；取值范围： true/false。该字段为预留字段，暂未启用。默认为true。
  --description
    optional    string    query    转发策略的描述信息。
  --display_all_rules
    optional    boolean    query    是否显示所有的rule信息。取值范围：false表示不显示（跟以前一样只显示ID）；true表示显示。
  --enterprise_project_id
    optional    string    query    企业项目ID。
    
    传入all_granted_eps表示查询所有有权限的企业项目资源；"0"表示查询默认企业项目资源；或者指定的企业项目ID下的资源。
  --id
    optional    string    query    转发策略ID。
  --limit
    optional    integer    query    分页查询中每页的转发策略个数
  --listener_id
    optional    string    query    转发策略所在的监听器ID。
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的转发策略的id。不指定时表示查询第一页。
  --name
    optional    string    query    转发策略名称。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --position
    optional    integer    query    转发优先级，从1递增，最高100。默认值：100；该字段为预留字段，暂未启用。
  --provisioning_status
    optional    string    query    转发策略的配置状态，可以为ACTIVE、PENDING_CREATE 或者ERROR。默认值：ACTIVE；该字段为预留字段，暂未启用。
  --redirect_listener_id
    optional    string    query    流量匹配后转发到的监听器的ID。
  --redirect_pool_id
    optional    string    query    流量匹配后转发到后端云服务器组的ID。
  --redirect_url
    optional    string    query    转发策略重定向到的url。该字段为预留字段，暂未启用。
```

## 请求示例

1. 执行 `hcloud ELB ListL7policies/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListL7policies/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "admin_state_up": true,
    "description": "value",
    "display_all_rules": true,
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "listener_id": "value",
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "position": 1,
    "provisioning_status": "value",
    "redirect_listener_id": "value",
    "redirect_pool_id": "value",
    "redirect_url": "value"
  }
}
```

```bash
hcloud ELB ListL7policies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  l7policies.[N].id
    string    转发策略ID
  l7policies.[N].name
    string    转发策略名称
  l7policies.[N].rules.[N].id
    string    资源ID
  l7policies.[N].action
    string    转发策略的转发动作；取值：REDIRECT_TO_POOL：转发到后端云服务器组；REDIRECT_TO_LISTENER：重定向到监听器
  l7policies.[N].provisioning_status
    string    健康检查的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  l7policies.[N].tenant_id
    string    转发策略所在的项目ID。
  l7policies.[N].project_id
    string    转发策略所在的项目ID。
  l7policies.[N].admin_state_up
    boolean    转发策略的管理状态；该字段为预留字段，暂未启用。默认为true。
  l7policies.[N].description
    string    转发策略额描述信息
  l7policies.[N].listener_id
    string    转发策略对应的监听器ID
  l7policies.[N].redirect_pool_id
    string    转发到pool的ID。转发到pool的ID。当action为REDIRECT_TO_POOL时生效。
  l7policies.[N].redirect_listener_id
    string    转发到的listener的ID，当action为REDIRECT_TO_LISTENER时生效。
  l7policies.[N].redirect_url
    string    转发到的url。该字段未启用。
  l7policies.[N].position
    integer    转发策略的优先级，从1递增，最高100。该字段为预留字段，暂未启用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "l7policies": [
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "",
      "id": "5ae0e1e7-5f0f-47a1-b39f-5d4c428a1586",
      "listener_id": "26058b64-6185-4e06-874e-4bd68b7633d0",
      "name": "",
      "position": 2,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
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
    },
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "",
      "id": "6cfd9d89-1d7e-4d84-ae1f-a8c5ff126f72",
      "listener_id": "e1310063-00de-4867-ab55-ccac4d9db364",
      "name": "",
      "position": 1,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": "59eebd7b-c68f-4f8a-aa7f-e062e84c0690",
      "redirect_url": null,
      "rules": [
        {
          "id": "f4499f48-de3d-4efe-926d-926aa4d6aaf5"
        }
      ],
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
