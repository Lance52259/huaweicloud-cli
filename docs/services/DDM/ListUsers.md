# ListUsers

查询DDM帐号列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    DDM实例帐号名称。
  users.[N].status
    string    DDM实例帐号状态。
  users.[N].base_authority.[N]
    array<string>    DDM实例帐号的基础权限。
    
    取值为：CREATE、DROP、ALTER、INDEX、INSERT、DELETE、UPDATE、SELECT
  users.[N].password_last_changed
    integer    DDM实例账号的密码修改时间，UNIX时间戳格式。
  users.[N].extend_authority.[N]
    array<string>    DDM实例帐号的扩展权限。2021年8月开始不支持该字段，9月会去掉该字段。
    
    取值为：fulltableDelete、fulltableSelect、fulltableUpdate
  users.[N].description
    string    DDM实例帐号的描述。
  users.[N].created
    integer    DDM实例帐号的创建时间，UNIX时间戳格式。
  users.[N].databases.[N].name
    string    DDM实例帐号关联的逻辑库名称。
  users.[N].databases.[N].description
    string    逻辑库的描述信息。
  page_no
    integer    当前页码
  page_size
    integer    当前页码的数据条数
  total_record
    integer    总条数
  total_page
    integer    总页数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_no": 1,
  "page_size": 10,
  "total_page": 1,
  "total_record": 1,
  "users": [
    {
      "base_authority": [
        "SELECT"
      ],
      "created": 1624929238939,
      "databases": [
        {
          "description": "逻辑库",
          "name": "zhxtest"
        }
      ],
      "description": "帐号",
      "name": "ddmtest",
      "password_last_changed": 1624929238939,
      "status": "RUNNING"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
