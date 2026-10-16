# CreateStarRocksDatabaseUser

创建StarRocks数据库账号。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GaussDB CreateStarRocksDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateStarRocksDatabaseUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "databases": [
      {}
    ],
    "ddl": 1,
    "dml": 1,
    "password": "value",
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateStarRocksDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
