# CreateDbUser

在指定实例中创建数据库帐号。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 01 /v3/{{project_id}}/instances/{{instance_id}}/db_user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --name
    required    string    body    数据库用户名称。
    数据库帐号名称在1到32个字符之间，由字母、数字、中划线或下划线组成，不能包含其他特殊字符。
    - 若数据库版本为MySQL5.6，帐号长度为1～16个字符。
    - 若数据库版本为MySQL5.7和8.0，帐号长度为1～32个字符。
  --password
    required    string    body    数据库帐号密码。
    
    取值范围：
    
    非空，由大小写字母、数字和特殊符号~!@#$%^*-_=+?,()&组成，长度8~32个字符，不能和数据库帐号“name”或“name”的逆序相同。
    
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --comment
    optional    string    body    数据库用户备注。
    取值范围：长度1~512个字符。目前仅支持MySQL 8.0.25及以上版本。
  --databases.[N].name
    optional    string    body    已有数据库名称。
  --databases.[N].readonly
    optional    boolean    body    是否为只读权限。
  --hosts.[N]
    optional    array<string>    body    授权用户登录主机IP列表
    • 若IP地址为%，则表示允许所有地址访问MySQL实例。
    • 若IP地址为“10.10.10.%”，则表示10.10.10.X的IP地址都可以访问该MySQL实例。
    • 支持添加多个IP地址。
  --is_privilege
    optional    boolean    body    是否创建高权限用户。
    • 默认为false，暂不支持设置为true
```

## 请求示例

1. 执行 `hcloud RDS CreateDbUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateDbUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "comment": "value",
    "databases": [
      {
        "name": "value",
        "readonly": true
      }
    ],
    "hosts": [
      {}
    ],
    "is_privilege": true,
    "name": "value",
    "password": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateDbUser --cli-profile=profileName --cli-jsonInput=request.json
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
