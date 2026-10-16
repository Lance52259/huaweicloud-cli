# ListUser

获取用户列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth ListUser/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    用户数
  users.[N].id
    string    用户id
  users.[N].name
    string    用户名，长度4~31之间，首位不能为数字，特殊字符只能包含下划线“_”、中划线“-”和空格
  users.[N].role
    string    角色类型：管理员(ADMIN)、操作者(OPERATOR)
  users.[N].status
    string    状态
  users.[N].email
    string    用户邮箱，需符合邮箱格式
  users.[N].phone
    string    用户手机号，纯数字，长度小于等于32位。必须与国家码同时存在。
  users.[N].areacode
    string    国家码。中国大陆为“0086”
  users.[N].is_domain_owner
    boolean    是否domain用户
  users.[N].create_time
    string    用户创建时间，UTC时间
  users.[N].pwd_status
    boolean    是否需要修改密码
  users.[N].update_time
    string    更新时间，UTC时间
  users.[N].source
    string    来源，PLATFORM或者IAM
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "users": [
    {
      "areacode": "0086",
      "create_time": "2021-01-15T02:45:38Z",
      "email": "example@huawei.com",
      "id": "7116d09f88fa41908676fdd4b039...",
      "is_domain_owner": true,
      "name": "user",
      "phone": "12345678910",
      "pwd_status": true,
      "role": "ADMIN",
      "source": "PLATFORM",
      "status": "ACTIVE",
      "update_time": "2021-01-15T02:45:38Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
