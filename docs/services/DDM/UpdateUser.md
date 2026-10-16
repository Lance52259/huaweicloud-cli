# UpdateUser

修改现有DDM帐号的权限或者与逻辑库的管理关系。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/users/{{username}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --username
    required    string    path    需要修改的DDM帐号名称。
  --user.base_authority.[N]
    optional    array<string>    body    DDM实例帐号的基础权限，默认值为原DDM帐号权限。
    
    取值为：CREATE、DROP、ALTER、INDEX、INSERT、DELETE、UPDATE、SELECT
  --user.databases.[N].name
    optional    string    body    逻辑库名称，不区分大小写，databases和name字段必须同时缺失或者同时存在。
    
    默认值为空
  --user.description
    optional    string    body    DDM实例帐号的描述信息，长度不能超过256个字符。
    
    默认值为空。
```

## 请求示例

1. 执行 `hcloud DDM UpdateUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM UpdateUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user": {
      "base_authority": [
        {}
      ],
      "databases": [
        {
          "name": "value"
        }
      ],
      "description": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "username": "value"
  }
}
```

```bash
hcloud DDM UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    DDM实例帐号名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "ddmtest"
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
