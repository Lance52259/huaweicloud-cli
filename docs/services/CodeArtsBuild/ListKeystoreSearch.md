# ListKeystoreSearch

查询租户下文件列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v2/keystore/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page
    optional    integer    query    分页页码，表示从此页开始查询， page大于等于1
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
  --search
    optional    string    query    搜索的文件名
```

## 请求示例

```bash
hcloud CodeArtsBuild ListKeystoreSearch --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.total
    number    总数
  result.keystore_list.[N].id
    string    文件ID
  result.keystore_list.[N].permission.keystore_id
    string    文件ID
  result.keystore_list.[N].permission.setting
    boolean    是否有设置权限
  result.keystore_list.[N].permission.delete
    boolean    是否有删除权限
  result.keystore_list.[N].permission.modify
    boolean    是否有修改权限
  result.keystore_list.[N].permission.usage
    boolean    是否有使用权限
  result.keystore_list.[N].create_time_stamp
    string    创建时间戳
  result.keystore_list.[N].update_time_stamp
    string    修改时间戳
  result.keystore_list.[N].domain_id
    string    租户ID
  result.keystore_list.[N].domain_name
    string    租户名
  result.keystore_list.[N].keystore_name
    string    文件名
  result.keystore_list.[N].create_user_id
    string    文件创建者用户ID
  result.keystore_list.[N].create_user_name
    string    文件创建者用户名
  result.keystore_list.[N].update_user_id
    string    文件修改者用户ID
  result.keystore_list.[N].update_user_name
    string    文件修改者用户名
  result.keystore_list.[N].share
    number    是否共享，开启后允许租户内所有成员在编译构建中使用该文件
  result.keystore_list.[N].create_time
    string    更新时间
  result.keystore_list.[N].update_time
    string    更新时间
  result.keystore_list.[N].description
    string    描述信息
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "keystore_list": [
      {
        "create_time": "2024-9-23 17:42",
        "create_time_stamp": "1727084554",
        "create_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "create_user_name": "testUser",
        "description": "",
        "domain_id": "60021bab32fd450aa2cb89226f425e06",
        "domain_name": "testUser",
        "id": "787dd84682aa4e78947af56277422259",
        "keystore_name": "settings1111.xml",
        "permission": {
          "can_absent": null,
          "delete": true,
          "id": null,
          "is_creator": null,
          "keystore_id": "787dd84682aa4e78947af56277422259",
          "last_update_time": null,
          "modify": true,
          "region": null,
          "setting": true,
          "usage": true,
          "user_name": null
        },
        "region": null,
        "share": 1,
        "update_time": "2024-9-23 17:42",
        "update_time_stamp": "1727084565",
        "update_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "update_user_name": "testUser"
      }
    ],
    "total": 1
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
