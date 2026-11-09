# UpdateJobResourceOwner

用于修改程序包的owner。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v2.0/{{project_id}}/resources/owner`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_name
    required    string    body    组名,名称只能包含数字、英文字母、点、下划线和中划线,长度不能超过64字符
  --new_owner
    required    string    body    新用户名,只能包含数字、英文字母、下划线和中划线且不能以数字开头,长度在5-32字符之间
  --resource_name
    optional    string    body    包名,包名,长度（包含文件后缀）不能超过128个字符
```

## 请求示例

```bash
hcloud DLI UpdateJobResourceOwner --cli-profile=profileName --project_id=value --group_name=value --new_owner=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "is_success": "true",
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "No such user. userName: ss."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
