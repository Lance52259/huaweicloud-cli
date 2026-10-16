# ShowUser

查询用户详情。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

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
  --user_name
    required    string    path    **参数解释**：
    用户名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowUser --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key
    string    **参数解释**：
    用户名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  secret_key
    string    **参数解释**：
    密钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  white_remote_address
    string    **参数解释**：
    IP白名单。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  admin
    boolean    **参数解释**：
    是否为管理员。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是管理员。
    - false：不是管理员。
    **默认取值**：
    不涉及。
  default_topic_perm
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
  default_group_perm
    string    **参数解释**：
    默认的消费组权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SUB：拥有订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
  topic_perms.[N].name
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  topic_perms.[N].perm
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
  group_perms.[N].name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  group_perms.[N].perm
    string    **参数解释**：
    消费组权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SUB：拥有订阅权限。
    - DENY：无权限。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
