# CreateGaussMySqlDatabaseUser

创建云数据库TaurusDB实例数据库用户。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --users.[N].name
    required    string    body    数据库用户名称，数据库用户名称在1到32个字符之间，由字母、数字、下划线组成，不能包含其他特殊字符。
  --users.[N].password
    required    string    body    数据库用户密码，不能同用户名称相同，非空，至少包含以下字符中的三种：大写字母、小写字母、数字和特殊符号~!@#$%^*-_=+?,()&组成，长度8~32个字符。
    
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --users.[N].comment
    optional    string    body    数据库备注,长度不能超过512个字符，不能包含回车和特殊字符!<"='>&。
    
    该字段只针对新版本的实例生效，必须大于等于指定的内核版本-2.0.13.0，如果不符合内核版本要求，参考升级内核版本升级至最新。
  --users.[N].databases.[N].name
    optional    string    body    数据库名称。
  --users.[N].databases.[N].readonly
    optional    boolean    body    是否为只读权限：
    - true，表示只读。
    - false，表示可读写。
  --users.[N].hosts.[N]
    optional    array<string>    body    主机IP地址，即允许数据库用户在当前主机连接数据库，默认IP地址为%，表示允许所有地址访问TaurusDB实例。若IP地址为“10.10.10.%”，则表示10.10.10.X的IP地址都可以访问该TaurusDB实例。若您需要添加多个IP地址，请用英文逗号隔开（逗号前后都不能加空格），例如192.168.0.1,172.16.213.9，一次最多创建50个。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateGaussMySqlDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlDatabaseUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "users": [
      {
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
        "name": "value",
        "password": "value"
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
hcloud GaussDB CreateGaussMySqlDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
