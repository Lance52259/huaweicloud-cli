# AllowDbPrivilege

在指定实例的数据库中, 设置帐号的权限。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 02 /v3/{{project_id}}/instances/{{instance_id}}/db_privilege`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --db_name
    required    string    body    数据库名称。
    
    数据库名称在1到63个字符之间，由字母、数字、或下划线组成，不能包含其他特殊字符，不能以“pg”和数字开头，且不能和RDS for PostgreSQL模板库重名。
    
    RDS for PostgreSQL模板库包括postgres， template0 ，template1。
  --users.[N].name
    required    string    body    数据库帐号名称。
    
    数据库帐号名称在1到63个字符之间，由字母、数字、或下划线组成，不能包含其他特殊字符，不能以“pg”和数字开头，不能和系统用户名称相同且帐号名称必须存在。
    
    系统用户包括“rdsAdmin”,“ rdsMetric”, “rdsBackup”, “rdsRepl”,“ rdsProxy”, “rdsDdm”。
  --users.[N].readonly
    required    boolean    body    数据库帐号权限。
    - true：只读。
    - false：可读可写。
  --users.[N].schema_name
    required    string    body    schema名称。
    
    schema名称在1到63个字符之间，由字母、数字、或下划线组成，不能包含其他特殊字符，不能以“pg”和数字开头，不能和RDS for PostgreSQL模板库重名，且schema名称必须存在。
    
    RDS for PostgreSQL模板库包括postgres， template0 ，template1。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS AllowDbPrivilege --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS AllowDbPrivilege --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_name": "value",
    "users": [
      {
        "name": "value",
        "readonly": true,
        "schema_name": "value"
      }
    ]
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
hcloud RDS AllowDbPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resp": "successful"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
