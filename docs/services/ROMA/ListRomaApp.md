# ListRomaApp

查询应用列表，支持条件查询，所有条件是并且的关系

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --auth_role
    optional    string    query    获取拥有指定权限应用
  --favorite
    optional    boolean    query    查询收藏的应用
    - 未提供时，查询当前用户有权限的所有应用
    - 为true时，获取收藏的应用
    - 为false时，获取未被收藏的应用
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    应用名称，模糊匹配
  --offset
    optional    integer    query    偏移量，大于等于0
  --owner
    optional    boolean    query    查询有权限访问的应用
    - 未提供时，查询当前用户有权限的所有应用
    - 为true时，查询当前用户创建的应用
    - 为false时，查询非当前用户创建的有权限的应用，比如其它人共享的应用
  --user_name
    optional    string    query    从当前调用者有权限的所有应用中过滤出指定用户名有权限的应用
```

## 请求示例

1. 执行 `hcloud ROMA ListRomaApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListRomaApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "auth_role": "value",
    "favorite": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": true,
    "user_name": "value"
  }
}
```

```bash
hcloud ROMA ListRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总的数量
  size
    integer    当前页数量
  apps.[N].id
    string    应用ID
  apps.[N].name
    string    应用名称
    - 字符集：支持中文、英文字母、数字、中划线、下划线、点、空格和中英文圆括号
    - 约束：实例下唯一
  apps.[N].remark
    string    应用描述
  apps.[N].roles.[N]
    array<string>    应用权限角色
    - read：应用下资源只读权限，至少要存在此权限，包括API调试
    - access：应用下资源的访问管理权限
    - delete：应用下资源的删除权限
    - modify：应用下资源的修改权限，包括API发布、下线
    - admin：应用和应用下资源的权限
    - 仅提供admin时，会自动应用其它所有权限
    - 未提供read时会自动应用read权限
  apps.[N].create_time
    string    创建UTC时间
  apps.[N].update_time
    string    创建UTC时间
  apps.[N].created_user.user_id
    string    创建应用的用户ID
  apps.[N].created_user.user_name
    string    创建应用的用户名称
  apps.[N].last_updated_user.user_id
    string    最后修改者的用户ID
  apps.[N].last_updated_user.user_name
    string    最后修改者的用户名
  apps.[N].owner
    boolean    是否是应用拥有者
  apps.[N].key
    string    应用认证访问KEY,未提供时随机生成
    - 字符集：支持中文、英文字母、数字、中划线、下划线、@号和点，以字母或中文或数字开头
    - 约束：实例下唯一
  apps.[N].favorite
    boolean    是否收藏应用，收藏的应用会在列表里优先显示
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
      "name": "AppName",
      "remark": "应用示例描述备注"
    }
  ],
  "create_time": "2019-12-06T06:49:04Z",
  "created_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "favorite": true,
  "key": "TEI95R8RZ2pIf8UM",
  "last_updated_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "owner": "true,",
  "roles": [
    "read, access, delete, modify, admin,"
  ],
  "size": "0,",
  "total": "0,",
  "update_time": "2019-12-06T06:49:04Z"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
