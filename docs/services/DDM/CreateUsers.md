# CreateUsers

DDM帐号用于连接和管理逻辑库。一个DDM实例最多能创建100个DDM帐号，一个DDM帐号可以关联多个逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --users.[N].base_authority.[N]
    required    array<string>    body    DDM实例帐号的基础权限。
    
    取值为：CREATE、DROP、ALTER、INDEX、INSERT、DELETE、UPDATE、SELECT
  --users.[N].name
    required    string    body    DDM实例帐号名称，命名要求如下。
    
    - 长度为1-32个字符。
    - 必须以字母开头。
    - 可以包含字母，数字、下划线，不能包含其它特殊字符。
  --users.[N].password
    required    string    body    DDM实例帐号密码。
  --users.[N].databases.[N].name
    optional    string    body    关联逻辑库名称。
  --users.[N].description
    optional    string    body    DDM实例帐号的描述，最大长度不能超过256。默认值为空。
```

## 请求示例

1. 执行 `hcloud DDM CreateUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "users": [
      {
        "base_authority": [
          {}
        ],
        "databases": [
          {
            "name": "value"
          }
        ],
        "description": "value",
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

```bash
hcloud DDM CreateUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    DDM实例帐号名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "name": "DDMuser1"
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
