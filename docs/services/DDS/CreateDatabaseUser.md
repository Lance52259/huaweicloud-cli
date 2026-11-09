# CreateDatabaseUser

创建数据库用户。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-user`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --roles.[N].role_db_name
    required    string    body    被继承角色所在数据库名称。
    - 长度为1~64位，可以包含大写字母（A~Z）、小写字母（a~z）、数字（0~9）、下划线。
  --roles.[N].role_name
    required    string    body    被继承角色的名称。
    - 长度为1~64位，可以包含大写字母（A~Z）、小写字母（a~z）、数字（0~9）、中划线、下划线和点。
  --user_name
    required    string    body    数据库用户名称。
    - 长度为1~64位，可以包含大写字母（A~Z）、小写字母（a~z）、数字（0~9）、中划线、下划线和点。
  --user_pwd
    required    string    body    数据库用户密码。
    - 长度为8~32位，必须是大写字母（A~Z）、小写字母（a~z）、数字（0~9）、特殊字符~!@#%^*-_=+?的组合。
    - 建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --db_name
    optional    string    body    新用户所在的数据库，默认为“admin”。
    - 长度为1~64位，可以包含大写字母（A~Z）、小写字母（a~z）、数字（0~9）、下划线。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDS CreateDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS CreateDatabaseUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_name": "string",
    "roles": [
      {
        "role_db_name": "string",
        "role_name": "string"
      }
    ],
    "user_name": "string",
    "user_pwd": "string"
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
hcloud DDS CreateDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
