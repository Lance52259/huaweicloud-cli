# KeystoneListUsers

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询IAM用户列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    IAM用户所属账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --enabled
    optional    boolean    query    是否启IAM用户，true为启用，false为停用，默认为true。
  --name
    optional    string    query    IAM用户名。
  --password_expires_at
    optional    string    query    密码过期时间，格式为：password_expires_at={operator}:{timestamp}。timestamp格式为：YYYY-MM-DDTHH:mm:ssZ。示例：
    
    ```
    password_expires_at=lt:2016-12-08T22:02:00Z
    ```
    > - operator取值范围：lt，lte，gt，gte，eq，neq。
    > - lt：过期时间小于timestamp。
    > - lte：过期时间小于等于timestamp。
    > - gt：过期时间大于timestamp。
    > - gte：过期时间大于等于timestamp。
    > - eq：过期时间等于timestamp。
    > - neq：过期时间不等于timestamp。
```

## 请求示例

1. 执行 `hcloud IAM KeystoneListUsers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneListUsers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "enabled": true,
    "name": "value",
    "password_expires_at": "value"
  }
}
```

```bash
hcloud IAM KeystoneListUsers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  users.[N].pwd_status
    boolean    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
  users.[N].domain_id
    string    IAM用户所属账号ID。
  users.[N].last_project_id
    string    IAM用户退出系统前，在控制台最后访问的项目ID。
  users.[N].name
    string    IAM用户名。
  users.[N].description
    string    IAM用户描述信息。
  users.[N].password_expires_at
    string    IAM用户密码过期时间（UTC时间），“null”表示密码不过期。
  users.[N].links.self
    string    资源链接地址。
  users.[N].links.previous
    string    前一邻接资源链接地址。
  users.[N].links.next
    string    后一邻接资源链接地址。
  users.[N].id
    string    IAM用户ID。
  users.[N].enabled
    boolean    IAM用户是否启用。true表示启用，false表示停用，默认为true。
  users.[N].pwd_strength
    string    IAM用户的密码强度。high：密码强度高；mid：密码强度中等；low：密码强度低。
  users.[N].access_mode
    string    IAM用户访问方式。
    - default：默认访问模式，编程访问和管理控制台访问。
    - programmatic：编程访问。
    - console：管理控制台访问。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/users"
  },
  "users": [
    {
      "description": "IAMDescriptionA",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07667db96a00265f1fc0c003a3b1c6cd",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07667db96a00265f1fc0c003a3b1c6cd"
      },
      "name": "IAMUserA",
      "password_expires_at": null
    },
    {
      "description": "IAMDescriptionB",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07609fb9358010e21f7bc003751c7c32",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
      },
      "name": "IAMUserB",
      "password_expires_at": null,
      "pwd_status": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
