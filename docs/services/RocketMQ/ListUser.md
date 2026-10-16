# ListUser

查询用户列表。

- 云服务：RocketMQ（RocketMQ）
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
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    当次查询返回的实例最大个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ListUser --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].access_key
    string    **参数解释**：
    用户名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  users.[N].secret_key
    string    **参数解释**：
    密钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  users.[N].white_remote_address
    string    **参数解释**：
    IP白名单。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  users.[N].admin
    boolean    **参数解释**：
    是否为管理员。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是管理员。
    - false：不是管理员。
    **默认取值**：
    不涉及。
  users.[N].default_topic_perm
    string    **参数解释**：
    默认的主题权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - PUB：拥有发布权限。
    - SUB：拥有订阅权限。
    - PUB|SUB：拥有发布订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
  users.[N].default_group_perm
    string    **参数解释**：
    默认的消费组权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SUB：拥有订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
  users.[N].topic_perms.[N].name
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  users.[N].topic_perms.[N].perm
    string    **参数解释**：
    Topic权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - PUB：拥有发布权限。
    - SUB：拥有订阅权限。
    - PUB|SUB：拥有发布订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
  users.[N].group_perms.[N].name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  users.[N].group_perms.[N].perm
    string    **参数解释**：
    消费组权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SUB：拥有订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
  total
    number    **参数解释**：
    总用户个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "users": [
    {
      "access_key": "test_01",
      "admin": false,
      "default_group_perm": "DENY",
      "default_topic_perm": "SUB",
      "group_perms": [],
      "secret_key": "Abcd1234!",
      "topic_perms": [],
      "white_remote_address": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
