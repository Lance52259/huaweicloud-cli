# CreateL7policy

创建listener关联的转发策略

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/l7policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy.action
    required    string    body    转发策略的转发动作；取值：REDIRECT_TO_POOL：转发到后端云服务器组；REDIRECT_TO_LISTENER：重定向到监听器
  --l7policy.listener_id
    required    string    body    转发策略对应的监听器ID。当action为REDIRECT_TO_POOL时，只支持创建在PROTOCOL为HTTP或TERMINATED_HTTPS的listener上。 当action为REDIRECT_TO_LISTENER时，只支持创建在PROTOCOL为HTTP的listener上。
  --l7policy.admin_state_up
    optional    boolean    body    转发策略的管理状态；该字段为预留字段，暂未启用。默认为true。
  --l7policy.description
    optional    string    body    转发策略额描述信息
  --l7policy.name
    optional    string    body    转发策略名称
  --l7policy.position
    optional    integer    body    转发策略的优先级，从1递增，最高100。该字段为预留字段，暂未启用。
  --l7policy.redirect_listener_id
    optional    string    body    转发到的listener的ID，当action为REDIRECT_TO_LISTENER时生效。当action为REDIRECT_TO_LISTENER时必选
  --l7policy.redirect_pool_id
    optional    string    body    转发到pool的ID。转发到pool的ID。当action为REDIRECT_TO_POOL时生效。当action为REDIRECT_TO_POOL时必选
  --l7policy.redirect_url
    optional    string    body    转发到的url。该字段未启用。
  --l7policy.rules.[N].admin_state_up
    optional    boolean    body    转发规则的管理状态；该字段为预留字段，暂未启用。默认为true。
  --l7policy.rules.[N].compare_type
    optional    string    body    转发规则的匹配方式。type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX， STARTS_WITH，EQUAL_TO。
  --l7policy.rules.[N].invert
    optional    boolean    body    是否反向匹配；取值范围：true/false。默认值：false；该字段为预留字段，暂未启用。
  --l7policy.rules.[N].key
    optional    string    body    匹配内容的键值。目前匹配内容为HOST_NAME和PATH时，该字段不生效。该字段能更新但不会生效。
  --l7policy.rules.[N].type
    optional    string    body    转发规则的匹配内容
  --l7policy.rules.[N].value
    optional    string    body    匹配内容的值。其值不能包含空格。使用说明：当type为HOST_NAME时，取值范围：String(100)，字符串只能包含英文字母、数字、“-”或“.”，且必须以字母或数字开头。当type为PATH时，取值范围：String(128)。当转发规则的compare_type为STARTS_WITH，EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:| \/()[]{}，且必须以"/"开头。
  --l7policy.tenant_id
    optional    string    body    转发策略所在的项目ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CreateL7policy/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateL7policy/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "l7policy": {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "string",
      "listener_id": "string",
      "name": "string",
      "position": 0,
      "redirect_listener_id": "string",
      "redirect_pool_id": "string",
      "redirect_url": "string",
      "rules": [
        {
          "admin_state_up": true,
          "compare_type": "string",
          "invert": true,
          "key": "string",
          "type": "HOST_NAME",
          "value": "string"
        }
      ],
      "tenant_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB CreateL7policy/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_LISTENER",
    "admin_state_up": true,
    "description": "",
    "id": "98da7cdb-64a8-40d8-bd1f-c5b1f48dbf07",
    "listener_id": "369f1208-ff1d-4f5a-a5e2-f1dc9c567a84",
    "name": "",
    "position": 100,
    "project_id": "601240b9c5c94059b63d484c92cfe308",
    "provisioning_status": "ACTIVE",
    "redirect_listener_id": "6edb5797-3615-4950-95eb-b60a8b1253a5",
    "redirect_pool_id": null,
    "redirect_url": null,
    "rules": [],
    "tenant_id": "601240b9c5c94059b63d484c92cfe308"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
