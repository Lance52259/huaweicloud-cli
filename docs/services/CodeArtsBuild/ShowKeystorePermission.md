# ShowKeystorePermission

文件管理查询权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v2/keystore/permission/{{keystore_id}}/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --keystore_id
    required    string    path    文件秘钥Id
  --page
    required    string    query    分页页码，表示从此页开始查询，page大于等于1
  --page_size
    required    integer    query    **参数解释**：
    每页显示的条目数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，小于等于100。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowKeystorePermission --cli-profile=profileName --keystore_id=value --page=value --page_size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    string    错误
  result.total
    integer    总数
  result.permission_list.[N].id
    string    权限id
  result.permission_list.[N].setting
    boolean    编辑权限
  result.permission_list.[N].delete
    boolean    是否有删除权限
  result.permission_list.[N].keystore_id
    string    文件密钥id
  result.permission_list.[N].modify
    boolean    是否有修改权限
  result.permission_list.[N].usage
    boolean    是否有使用权限
  result.permission_list.[N].user_name
    string    用户名
  result.permission_list.[N].is_creator
    boolean    是否是创建者
  result.permission_list.[N].can_absent
    boolean    是否可编辑
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "permission_list": [
      {
        "can_absent": false,
        "delete": true,
        "id": "2b0d4c2a799011efb818fa163ed0d7fd",
        "is_creator": true,
        "keystore_id": "787dd84682aa4e78947af56277422259",
        "modify": true,
        "setting": true,
        "usage": true,
        "user_name": "testUser"
      },
      {
        "can_absent": true,
        "delete": true,
        "id": "7eee02907a1d11efb818fa163ed0d7fd",
        "is_creator": false,
        "keystore_id": "787dd84682aa4e78947af56277422259",
        "modify": false,
        "setting": false,
        "usage": false,
        "user_name": "chengziyan"
      }
    ],
    "total": 2
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
