# AddRdsNoAgentDatabase

添加RDS数据库。V1版本已不再维护，待下线

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/dbss/audit/databases/rds`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --databases.[N].db_name
    required    string    body    数据库名称
  --databases.[N].enterprise_id
    required    string    body    企业项目ID
  --databases.[N].id
    required    string    body    数据库ID
  --databases.[N].instance_name
    required    string    body    数据库实例名称
  --databases.[N].ip
    required    string    body    数据库IP
  --databases.[N].port
    required    string    body    数据库端口
  --databases.[N].status
    required    string    body    数据库状态
    - ON：启用
    - OFF：关闭
  --databases.[N].type
    required    string    body    数据库类型
    - MYSQL：MySQL
    - ORACLE：Oracle
    - POSTGRESQL：PostgreSQL
    - TAURUS：Taurus DB
    - DWS：GaussDB(DWS)
    - GAUSSDBOPENGAUSS：GaussDB/openGauss
    - DDS：DDS(MongoDB)
  --databases.[N].version
    required    string    body    数据库版本
  --databases.[N].enterprise_name
    optional    string    body    企业项目名称
  --total_count
    optional    integer    body    总数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS AddRdsNoAgentDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS AddRdsNoAgentDatabase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "databases": [
      {
        "db_name": "rds1",
        "enterprise_id": 0,
        "enterprise_name": "default",
        "id": "123751d3ee2f47aea64822e98318c6a8in01",
        "instance_name": "rds1",
        "ip": "192.168.0.119",
        "port": 3306,
        "status": "ON",
        "type": "MySQL",
        "version": 8
      }
    ],
    "total_count": 0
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
hcloud DBSS AddRdsNoAgentDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  illegal_db_id.[N]
    array<string>    添加失败的数据库实例id
  legal_db_id.[N]
    array<string>    添加成功的数据库实例id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "illegal_db_id": [],
  "legal_db_id": [
    "123751d3ee2f47aea64822e98318c6a8in01",
    "2343f7285d684fed8b09fac201c3fc7ain01"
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
