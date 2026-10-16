# CreateProjectModule

查询项目的模块列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/module`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --module_name
    required    string    body    模块名称
  --owner.user_id
    required    string    body    用户32位字符串id
  --description
    optional    string    body    模块描述
  --parent_module_id
    optional    integer    body    父模块id
```

## 请求示例

1. 执行 `hcloud ProjectMan CreateProjectModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateProjectModule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "module_name": "value",
    "owner": {
      "user_id": "value"
    },
    "parent_module_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan CreateProjectModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    模块描述
  module_name
    string    模块名称
  module_id
    integer    模块id
  owner.user_id
    string    用户32位字符串id
  owner.user_num_id
    integer    用户数字id
  owner.user_name
    string    用户名称
  owner.nick_name
    string    用户昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"description\": \"module demo\",\n  \"module_name\": \"demo\",\n  \"module_id\": 46691,\n  \"owner\": {\n    \"user_id\": \"09d75cde5180d4481f91c018e89cb8e2\",\n    \"user_num_id\": 4091,\n    \"user_name\": \"demo_user_name_06\",\n    \"nick_name\": \"模块demo\"\n  }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
