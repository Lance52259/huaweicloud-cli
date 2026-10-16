# UpdateUser

修改用户参数（仅AMQP版本支持）。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --user_name
    required    string    path    用户名。
  --access_key
    required    string    body    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  --secret_key
    required    string    body    **参数解释**：
    密钥。
    **取值范围**：
    - 8-32个字符。
    - 至少包含以下字符中的3种：
       - 大写字母
       - 小写字母
       - 数字
       - 特殊字符`~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/?。
    - 不能与名称或倒序的名称相同。
  --vhosts.[N].conf
    required    string    body    **参数解释**：
    使用正则表达式匹配资源配置权限。例如，在输入框内输入“^janeway-.*”，则表示授权给该用户当前Vhost下，所有名称以“janeway-”开头的资源的配置权限。
    **取值范围**：
    不涉及。
  --vhosts.[N].read
    required    string    body    **参数解释**：
    使用正则表达式匹配资源读权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的读权限。
    **取值范围**：
    不涉及。
  --vhosts.[N].vhost
    required    string    body    **参数解释**：
    需要配置权限的Vhost名称，一个用户可以配置多个Vhost下的资源权限。
    **取值范围**：
    不涉及。
  --vhosts.[N].write
    required    string    body    **参数解释**：
    使用正则表达式匹配资源写权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的写权限。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RabbitMQ UpdateUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ UpdateUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_key": "value",
    "secret_key": "value",
    "vhosts": [
      {
        "conf": "value",
        "read": "value",
        "vhost": "value",
        "write": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud RabbitMQ UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  secret_key
    string    **参数解释**：
    密钥。
    **取值范围**：
    - 8-32个字符。
    - 至少包含以下字符中的3种：
       - 大写字母
       - 小写字母
       - 数字
       - 特殊字符`~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/?。
    - 不能与名称或倒序的名称相同。
  vhosts.[N].vhost
    string    **参数解释**：
    需要配置权限的Vhost名称，一个用户可以配置多个Vhost下的资源权限。
    **取值范围**：
    不涉及。
  vhosts.[N].conf
    string    **参数解释**：
    使用正则表达式匹配资源配置权限。例如，在输入框内输入“^janeway-.*”，则表示授权给该用户当前Vhost下，所有名称以“janeway-”开头的资源的配置权限。
    **取值范围**：
    不涉及。
  vhosts.[N].write
    string    **参数解释**：
    使用正则表达式匹配资源写权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的写权限。
    **取值范围**：
    不涉及。
  vhosts.[N].read
    string    **参数解释**：
    使用正则表达式匹配资源读权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的读权限。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key": "admin123",
  "secret_key": "**************",
  "vhosts": [
    {
      "conf": "^janeway-.*",
      "read": ".*",
      "vhost": "default",
      "write": ".*"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
