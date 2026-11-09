# CreateStarRocksDatabaseUser

创建StarRocks数据库账号。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --databases.[N]
    required    array<string>    body    数据库列表。
  --password
    required    string    body    账户密码。
    - 8-32个字符
    - 不能与用户名或倒序的用户名相同
    - 至少包含以下字符中的三种：大写字母、小写字母、数字和特殊字符~！@#%^*-_=+?,
  --user_name
    required    string    body    数据库账户名。
    长度为2-32个字符，必须以小写字母开头，小写字母或数字结尾，可以包含小写字母、数字以及下划线，不能包含其它特殊字符。
  --ddl
    optional    integer    body    DDL权限，默认0。
    取值范围：
    - 0：无DDL权限
    - 1：有DDL权限
  --dml
    optional    integer    body    DML权限，默认2。
    取值范围：
    - 0：读写权限
    - 1：只读权限
    - 2：只读和设置权限
    - 3：读写和设置权限
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateStarRocksDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateStarRocksDatabaseUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "databases": [
      {}
    ],
    "ddl": 0,
    "dml": 2,
    "password": "Rds_1234",
    "user_name": "user_test"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateStarRocksDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    请求结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
