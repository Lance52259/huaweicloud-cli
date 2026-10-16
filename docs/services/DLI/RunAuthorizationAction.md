# RunAuthorizationAction

该API用于将DLI资源权限赋给、回收、更新指定的其他用户或项目。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    指定赋权或回收。值为：grant，revoke或update。
     说明：当用户同时拥有grant和revoke权限的时候才有权限使用update操作。
  --privileges.[N].object
    required    string    body    赋权的DLI资源，具体可参考https://support.huaweicloud.com/usermanual-dli/dli_01_0417.html
  --privileges.[N].privileges.[N]
    required    array<string>    body    待赋权，回收或更新的权限列表。
    说明：
    若“action”为“update”，更新列表为空，则表示回收用户在DLI的所有资源权限。
  --projectId
    optional    string    body    被赋权的项目ID，数据赋权给其他项目后，该项目的管理员将有权访问指定的数据库或数据表。
  --user_name
    optional    string    body    被赋权的用户名称，该用户将有权访问指定的DLI资源权限，被收回或者更新访问权限。
```

## 请求示例

1. 执行 `hcloud DLI RunAuthorizationAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RunAuthorizationAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "privileges": [
      {
        "object": "value",
        "privileges": [
          {}
        ]
      }
    ],
    "projectId": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RunAuthorizationAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
