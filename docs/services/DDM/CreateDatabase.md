# CreateDatabase

创建DDM逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --databases.[N].name
    required    string    body    逻辑库名称，需要满足以下条件：
    
    - 长度为2-48个字符。
    - 必须以小写字母开头。
    - 可以包含小写字母、数字、下划线，不能包含大写字母和其它特殊字符。
    - 禁用关键字：
     "information_schema"、"mysql"、"performance_schema"、"sys"。
  --databases.[N].shard_mode
    required    string    body    逻辑库的拆分模式。
    - cluster表示逻辑库是拆分模式。
    - single表示逻辑库是非拆分模式。
  --databases.[N].shard_number
    required    integer    body    同一种工作模式下逻辑库分片的数量。
    - shard_unit不为空， shard_unit与关联rds数量的乘积
    - shard_unit为空，大于关联的RDS数量，小于等于关联rds数量*64。
  --databases.[N].used_rds.[N].adminPassword
    required    string    body    关联RDS实例的密码。
  --databases.[N].used_rds.[N].adminUser
    required    string    body    关联RDS实例的用户。
  --databases.[N].used_rds.[N].id
    required    string    body    逻辑库关联的RDS的id
  --databases.[N].shard_unit
    optional    integer    body    单个RDS上的逻辑库分片数。非必选
    
    - 非拆分逻辑库，固定为1。
    - 拆分逻辑库，大于等于1，小于等于64。
```

## 请求示例

1. 执行 `hcloud DDM CreateDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "databases": [
      {
        "name": "value",
        "shard_mode": "value",
        "shard_number": 1,
        "shard_unit": 1,
        "used_rds": [
          {
            "adminPassword": "value",
            "adminUser": "value",
            "id": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].name
    string    逻辑库名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "name": "mytestdb"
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
