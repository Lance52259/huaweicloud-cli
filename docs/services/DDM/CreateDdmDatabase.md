# CreateDdmDatabase

创建DDM逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --dn_instances.[N].id
    required    string    body    逻辑库关联的DN实例的id
  --dn_instances.[N].user_name
    required    string    body    关联DN实例的用户名。
  --dn_instances.[N].user_password
    required    string    body    关联DN实例的用户密码。
  --name
    required    string    body    逻辑库名称，需要满足以下条件：
    
    - 长度为2-48个字符。
    - 必须以小写字母开头。
    - 可以包含小写字母、数字、下划线，不能包含大写字母和其它特殊字符。
    - 禁用关键字：
     "information_schema"、"mysql"、"performance_schema"、"sys"。
  --shard_mode
    required    string    body    逻辑库的拆分模式。
    - cluster表示逻辑库是拆分模式。
    - single表示逻辑库是非拆分模式。
  --shard_number
    required    integer    body    同一种工作模式下逻辑库分片的数量。
    - shard_unit不为空， shard_unit与关联DN数量的乘积
    - shard_unit为空，大于关联的DN数量，小于等于关联DN数量*64。
```

## 请求示例

1. 执行 `hcloud DDM CreateDdmDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateDdmDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dn_instances": [
      {
        "id": "value",
        "user_name": "value",
        "user_password": "value"
      }
    ],
    "name": "value",
    "shard_mode": "value",
    "shard_number": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDdmDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  name
    string    逻辑库名
  job_id
    string    工作流id。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "0e20f87b-cb3a-4612-a2ae-16e3f04e1f4c",
  "name": "mytestdb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
