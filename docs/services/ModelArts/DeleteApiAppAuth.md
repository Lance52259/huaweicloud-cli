# DeleteApiAppAuth

解除指定的API对APP的授权，请求用户对API所属服务必须有更新权限。同URL：/v1/{project_id}/app-auth/{service_id}/apis/{api_id}/auths

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/services/{{service_id}}/app-auth-apis/{{api_id}}/app-auth-api`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API编号。
  --service_id
    required    string    path    API所属的服务ID。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  --apps.[N].app_id
    optional    string    body    APP的编号，可通过查询APP列表获取。
  --workspace_id
    optional    string    body    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts DeleteApiAppAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts DeleteApiAppAuth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apps": [
      {
        "app_id": "25df548befcd471b94c8e7a3c81c101e"
      }
    ],
    "workspace_id": "string"
  },
  "path": {
    "api_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts DeleteApiAppAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  unauth_result.[N].api_id
    string    API的编号。
  unauth_result.[N].app_id
    string    APP的编号，可通过查询APP列表获取。
  unauth_result.[N].auth_id
    string    授权编号，授权失败时为空。
  unauth_result.[N].reason
    string    授权或者取消授权失败原因，授权成功时为空。
  unauth_result.[N].success
    boolean    授权或者取消授权是否成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "unauth_result": [
    {
      "api_id": "logic-api-fe84e858-49ec-41c6-80d7-a34fc22435c2",
      "app_id": "logic-app-9b9acb40-6df6-4623-9f87-e0dae781d867",
      "success": true
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
