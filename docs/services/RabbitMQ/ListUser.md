# ListUser

查询用户列表（仅AMQP版本支持）。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用[查询所有实例列表](ListInstancesDetails.xml)接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    分页查询单页数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50。
    **默认取值**：
    10。
  --offset
    optional    string    query    **参数解释**：
    分页查询偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0。
```

## 请求示例

```bash
hcloud RabbitMQ ListUser --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].access_key
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  users.[N].secret_key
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
  users.[N].vhosts.[N].vhost
    string    **参数解释**：
    需要配置权限的Vhost名称，一个用户可以配置多个Vhost下的资源权限。
    **取值范围**：
    不涉及。
  users.[N].vhosts.[N].conf
    string    **参数解释**：
    使用正则表达式匹配资源配置权限。例如，在输入框内输入“^janeway-.*”，则表示授权给该用户当前Vhost下，所有名称以“janeway-”开头的资源的配置权限。
    **取值范围**：
    不涉及。
  users.[N].vhosts.[N].write
    string    **参数解释**：
    使用正则表达式匹配资源写权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的写权限。
    **取值范围**：
    不涉及。
  users.[N].vhosts.[N].read
    string    **参数解释**：
    使用正则表达式匹配资源读权限。例如，在输入框内输入“.*”，则表示授权给该用户当前Vhost下，所有资源的读权限。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    总用户个数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "users": [
    {
      "access_key": "admin123",
      "secret_key": "**************",
      "vhosts": [
        {
          "conf": ".*",
          "read": ".*",
          "vhost": "default",
          "write": ".*"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
