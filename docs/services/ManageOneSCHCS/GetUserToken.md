# GetUserToken

该接口用来获取用户Token，可以通过用户名/密码，token换取token，assume_role的方式进行认证。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /v3/auth/tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --is_gm
    optional    boolean    query    IAM存在SM系列商密算法证书，且is_gm为true时，则返回SM系列商密算法Token，其他所有场景均返回非SM系列商密算法Token。
  --auth.identity.assume_role.domain_name
    optional    string    body    指定租户名
  --auth.identity.assume_role.restrict.roles.[N]
    optional    array<string>    body    权限信息
  --auth.identity.assume_role.xrole_name
    optional    string    body    该字段内容填为委托名称
  --auth.identity.methods.[N]
    optional    array<string>    body    -
  --auth.identity.password.user.domain.id
    optional    string    body    指定租户ID
  --auth.identity.password.user.domain.name
    optional    string    body    指定租户名
  --auth.identity.password.user.name
    optional    string    body    用户名
  --auth.identity.password.user.password
    optional    string    body    用户密码
  --auth.identity.token.id
    optional    string    body    IAM Token
  --auth.scope.domain.id
    optional    string    body    指定租户ID
  --auth.scope.domain.name
    optional    string    body    指定租户名
  --auth.scope.project.id
    optional    string    body    指定项目ID
  --auth.scope.project.name
    optional    string    body    指定项目名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS GetUserToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetUserToken --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "domain_name": "value",
          "restrict": {
            "roles": [
              {}
            ]
          },
          "xrole_name": "value"
        },
        "methods": [
          {}
        ],
        "password": {
          "user": {
            "domain": {
              "id": "value",
              "name": "value"
            },
            "name": "value",
            "password": "value"
          }
        },
        "token": {
          "id": "value"
        }
      },
      "scope": {
        "domain": {
          "id": "value",
          "name": "value"
        },
        "project": {
          "id": "value",
          "name": "value"
        }
      }
    }
  },
  "query": {
    "is_gm": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS GetUserToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "domain": {
      "id": "14215ee798a94bdf8132dd1e709c72cb",
      "name": "test"
    },
    "expires_at": "2026-02-26T00:53:56.763000Z",
    "issued_at": "2026-02-25T00:53:56.763000Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "fa163eb477ec3ecd0be8a88fdcfbc4ce",
        "name": "role1"
      },
      {
        "id": "fa163eb477ec3ecd0be8a88fe6fbc4d6",
        "name": "role2"
      },
      {
        "id": "fa163eb477ec3ecd0be8a88fdc3bc4cd",
        "name": "role3"
      }
    ],
    "user": {
      "domain": {
        "id": "14215ee798a94bdf8132dd1e709c72cb",
        "name": "test"
      },
      "id": "5681176a2c1b40e9bcbdb661103d0ab6",
      "name": "test"
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "Json data invalid or input parameter invalid",
    "title": "Bad Request"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "Unauthorized. The username or password is wrong.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
