# UpdateEndpointServicePermissionDesc

更新当前用户下终端节点服务白名单的描述信息

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/{{permission_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --permission_id
    required    string    path    白名单的ID。
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --permission.description
    required    string    body    终端节点服务白名单描述
```

## 请求示例

```bash
hcloud VPCEP UpdateEndpointServicePermissionDesc --cli-profile=profileName --project_id=value --permission_id=value --vpc_endpoint_service_id=value --permission.description=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N].id
    string    白名单表主键ID
  permissions.[N].permission
    string    权限格式为：iam:domain::domain_id或者organizations:orgPath::org_path其中，
     - “iam:domain::”和“organizations:orgPath::”为固定格式。
     - “domain_id”为可连接用户的账号ID，org_path可连接用户的组织路径
    domain_id类型支持输入包括“a~z”、“A~Z”、“0~9”或者“*”，org_path类型支持“a~z”、“A~Z”、“0~9”、“/-*?”或者“*”。
    “*”表示所有终端节点可连接。
    例如：iam:domain::6e9dfd51d1124e8d8498dce894923a0dd或者organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
  permissions.[N].permission_type
    string    终端节点服务白名单类型。
     - domainId：基于账户ID配置终端节点服务白名单。
     - orgPath：基于账户所在组织路径配置终端节点服务白名单。
  permissions.[N].description
    string    终端节点服务白名单描述
  permissions.[N].created_at
    string    白名单创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    {
      "created_at": "2022-06-16T09:48:21Z",
      "description": "终端节点服务添加白名单",
      "id": "849046d9-7342-44ba-b2d2-367d8de6311b",
      "permission": "*"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
