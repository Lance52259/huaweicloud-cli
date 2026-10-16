# AddRdsNoAgentDatabase

添加RDS数据库。V1版本已不再维护，待下线

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/dbss/audit/databases/rds`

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

1. 执行 `hcloud DBSS AddRdsNoAgentDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS AddRdsNoAgentDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "databases": [
      {
        "db_name": "value",
        "enterprise_id": "value",
        "enterprise_name": "value",
        "id": "value",
        "instance_name": "value",
        "ip": "value",
        "port": "value",
        "status": "value",
        "type": "value",
        "version": "value"
      }
    ],
    "total_count": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS AddRdsNoAgentDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
