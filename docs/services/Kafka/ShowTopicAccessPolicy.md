# ShowTopicAccessPolicy

查询用户权限。

Kafka实例开启SASL功能时，才支持多用户管理的功能。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/topics/{{topic_name}}/accesspolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topic_name
    required    string    path    Topic名称。
```

## 请求示例

```bash
hcloud Kafka ShowTopicAccessPolicy --cli-profile=profileName --project_id=value --instance_id=value --topic_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    Topic名称。
  topic_type
    integer    **参数解释**：
    Topic类型。
    **取值范围**：
    - 0：普通Topic。
    - 1：系统(内部)Topic。
  policies.[N].owner
    boolean    是否为创建Topic时所选择的用户。
  policies.[N].user_name
    string    用户名。
  policies.[N].access_policy
    string    权限类型。
    - all：拥有发布、订阅权限。
    - pub：拥有发布权限。
    - sub：拥有订阅权限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "topic-test",
  "policies": [
    {
      "access_policy": "pub",
      "owner": false,
      "user_name": "xxxa"
    },
    {
      "access_policy": "all",
      "owner": false,
      "user_name": "root"
    }
  ],
  "topic_type": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
