# ValidateInstanceConnection

RDS for SQL Server实例间或与远程SQL Server数据库的连通性测试

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replication/login-test`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --target_instance_id
    optional    string    body    连接目标实例id
  --user_info.login_user_name
    optional    string    body    登录名。
  --user_info.login_user_password
    optional    string    body    登录密码。要求密码长度在5~64位之间。
  --user_info.server_ip
    optional    string    body    服务器ip。
  --user_info.server_port
    optional    integer    body    端口号。
```

## 请求示例

1. 执行 `hcloud RDS ValidateInstanceConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ValidateInstanceConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "target_instance_id": "value",
    "user_info": {
      "login_user_name": "value",
      "login_user_password": "value",
      "server_ip": "value",
      "server_port": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ValidateInstanceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
