# AddRdsDatabaseNew

添加RDS数据库

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/audit/{{instance_id}}/databases/rds`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --databases.[N].id
    required    string    body    rds数据库id，可在查询rds数据库列表接口的ID字段获取。
  --databases.[N].type
    required    string    body    数据库类型
    - MYSQL：MySQL
    - ORACLE：Oracle
    - POSTGRESQL：PostgreSQL
    - SQLSERVER：SQL Server
    - DAMENG：DAMENG
    - TAURUS：Taurus DB
    - DWS：GaussDB(DWS)
    - KINGBASE：Kingbase
    - MARIADB：MariaDB
    - GAUSSDBOPENGAUSS：GaussDB/openGauss
```

## 请求示例

```bash
hcloud DBSS AddRdsDatabaseNew --cli-profile=profileName --project_id=value --instance_id=value --databases.[N].id=value --databases.[N].type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ret_list.[N].id
    string    rds数据库id
  ret_list.[N].ret_status
    string    状态
    - SUCCESS：成功
    - FAILED：失败
  ret_list.[N].ret_message
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ret_list": [
    {
      "id": "123751d3ee2f47aea64822e98318c6a8in01",
      "ret_message": null,
      "ret_status": "SUCCESS"
    },
    {
      "id": "2343f7285d684fed8b09fac201c3fc7ain01",
      "ret_message": "Unknown error.",
      "ret_status": "FAILED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
