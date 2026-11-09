# CreateProjectModule

查询项目的模块列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/module`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateProjectModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateProjectModule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "模块描述",
    "module_name": "模块demo",
    "owner": {
      "user_id": "09d75cde5180d4481f91c018e89cb8e2"
    },
    "parent_module_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateProjectModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
