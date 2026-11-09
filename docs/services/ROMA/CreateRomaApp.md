# CreateRomaApp

创建应用

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --name
    required    string    body    应用名称
    - 字符集：支持中文、英文字母、数字、中划线、下划线、点、空格和中英文圆括号
    - 约束：实例下唯一
  --favorite
    optional    boolean    body    是否收藏应用，收藏的应用会在列表里优先显示
  --key
    optional    string    body    应用认证访问KEY,未提供时随机生成
    - 字符集：支持中文、英文字母、数字、中划线、下划线、@号和点，以字母或中文或数字开头
    - 约束：实例下唯一
  --remark
    optional    string    body    应用描述
  --secret
    optional    string    body    应用认证访问SECRET,未提供（字段不存在或值为null）时随机生成
    - 字符集：英文字母、数字、！、@、#、$、%、+、=、点、中划线、斜线/
    - 复杂度：满足大小写字母、数字、特殊字符的复杂度组合，考虑兼容性暂时可不做
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateRomaApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateRomaApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "favorite": true,
    "key": "TEI95R8RZ2pIf8UM",
    "name": "AppName",
    "remark": "应用示例描述备注",
    "secret": "JNs1VK3vLdTT9Djd"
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
hcloud ROMA CreateRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    应用ID
  name
    string    应用名称
    - 字符集：支持中文、英文字母、数字、中划线、下划线、点、空格和中英文圆括号
    - 约束：实例下唯一
  remark
    string    应用描述
  roles.[N]
    array<string>    应用权限角色
    - read：应用下资源只读权限，至少要存在此权限，包括API调试
    - access：应用下资源的访问管理权限
    - delete：应用下资源的删除权限
    - modify：应用下资源的修改权限，包括API发布、下线
    - admin：应用和应用下资源的权限
    - 仅提供admin时，会自动应用其它所有权限
    - 未提供read时会自动应用read权限
  create_time
    string    创建UTC时间
  update_time
    string    创建UTC时间
  created_user.user_id
    string    创建应用的用户ID
  created_user.user_name
    string    创建应用的用户名称
  last_updated_user.user_id
    string    最后修改者的用户ID
  last_updated_user.user_name
    string    最后修改者的用户名
  owner
    boolean    是否是应用拥有者
  key
    string    应用认证访问KEY,未提供时随机生成
    - 字符集：支持中文、英文字母、数字、中划线、下划线、@号和点，以字母或中文或数字开头
    - 约束：实例下唯一
  favorite
    boolean    是否收藏应用，收藏的应用会在列表里优先显示
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "2019-12-06T06:49:04.000Z",
  "created_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "favorite": true,
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "key": "TEI95R8RZ2pIf8UM",
  "last_updated_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "name": "AppName",
  "owner": true,
  "remark": "应用示例描述备注",
  "roles": [
    "read, access, delete, modify, admin"
  ],
  "update_time": "2019-12-06T06:49:04.000Z"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
