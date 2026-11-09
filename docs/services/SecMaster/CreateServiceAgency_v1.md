# CreateServiceAgency

根据body体中的角色和作用范围，创建委托，并将策略赋予给委托

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --organizations.[N].account_id
    optional    string    body    角色id
  --organizations.[N].organization_id
    optional    string    body    角色id
  --role_descriptions.[N].description
    optional    string    body    描述
  --role_descriptions.[N].display_name
    optional    string    body    角色名称
  --role_descriptions.[N].id
    optional    string    body    角色id
  --role_descriptions.[N].role_description
    optional    string    body    角色描述
  --role_descriptions.[N].scope
    optional    string    body    角色范围
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateServiceAgency/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateServiceAgency/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "organizations": [
      {
        "account_id": "78ce06b9b2484e9a8c40d38ca081c222",
        "organization_id": "78ce06b9b2484e9a8c40d38ca081c222"
      }
    ],
    "role_descriptions": [
      {
        "description": "获取RMS中租户资产信息",
        "display_name": "RMS ReadOnlyAccess",
        "id": "78ce06b9b2484e9a8c40d38ca081c222",
        "role_description": "资产管理服务只读权限",
        "scope": "DOMAIN"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateServiceAgency/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "csb.00180005",
  "error_msg": "Do not have the permission to create agency details. Ask the administrator to add the iam:agencies:createAgency permission."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "csb.00180001",
  "error_msg": "The system is busy. Please try again later."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
