# SetPostgresqlDbUserPwd

重置指定数据库帐号的密码。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 02 /v3/{{project_id}}/instances/{{instance_id}}/db_user/resetpwd`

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
  --name
    required    string    body    数据库帐号名称。
  --password
    required    string    body    数据库帐号密码。
    
    取值范围：
    
    非空，至少包含以下字符中的三种：大写字母、小写字母、数字和特殊符号~!@#%^*-_=+?,组成，长度8~32个字符，不能和数据库帐号“name”或“name”的逆序相同。
    
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SetPostgresqlDbUserPwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetPostgresqlDbUserPwd --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "value",
    "password": "value"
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
hcloud RDS SetPostgresqlDbUserPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "rdsuser",
  "password": "Test@123456"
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
