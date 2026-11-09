# CreateRule

创建规则

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    required    string    body    应用ID
  --name
    required    string    body    规则名称，支持英文大小写，数字，下划线和中划线,长度1-64
  --data_parsing_status
    optional    integer    body    数据解析状态，0-启用 1-停用，不填写时默认为1-禁用
  --description
    optional    string    body    描述，长度0-200
  --status
    optional    integer    body    规则状态 0-启用 1-停用，不填写时默认为0-启用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "string",
    "data_parsing_status": 0,
    "description": "string",
    "name": "string",
    "status": 0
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
hcloud ROMA CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    权限
  rule_id
    integer    规则ID
  name
    string    规则名称，支持英文大小写，数字，下划线和中划线,长度1-64
  app_id
    string    应用ID
  description
    string    描述
  status
    integer    规则状态 0-启用 1-停用
  data_parsing_status
    integer    数据解析状态，ENABLE时data_parsing必填 0-启用 1-停用
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
