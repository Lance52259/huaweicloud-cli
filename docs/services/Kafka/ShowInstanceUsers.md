# ShowInstanceUsers

查询用户列表。

Kafka实例开启SASL功能时，才支持多用户管理的功能。

- 云服务：Kafka（Kafka）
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
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud Kafka ShowInstanceUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].user_name
    string    用户名称。
    
    由英文字符开头，只能由英文字母、数字、中划线、下划线组成，长度为4~64的字符。
  users.[N].user_desc
    string    用户描述。
  users.[N].role
    string    用户角色。
  users.[N].default_app
    boolean    是否为默认应用。
  users.[N].created_time
    integer    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "created_time": 1615431764734,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "xxxa"
    },
    {
      "created_time": 1615364062463,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "test"
    },
    {
      "created_time": 1617194246328,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "ROOT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
