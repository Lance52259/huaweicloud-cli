# BatchAddEndpointServicePermissions

批量添加当前用户下终端节点服务的白名单，支持添加描述信息。
说明
本账号默认在自身用户的终端节点服务的白名单中。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --permissions.[N].description
    required    string    body    终端节点服务白名单描述
  --permissions.[N].permission
    required    string    body    权限格式为：iam:domain::domain_id或者organizations:orgPath::org_path其中，
     - “iam:domain::”和“organizations:orgPath::”为固定格式。
     - “domain_id”为可连接用户的账号ID，org_path可连接用户的组织路径
    domain_id类型支持输入包括“a~z”、“A~Z”、“0~9”或者“*，最大长度可以传64；
    org_path类型支持“a~z”、“A~Z”、“0~9”、“/-*?”或者“*”，最大长度可以传1024；
    例如：iam:domain::6e9dfd51d1124e8d8498dce894923a0dd或者organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
  --permission_type
    optional    string    body    终端节点服务白名单类型。
     - domainId：基于账户ID配置终端节点服务白名单。
     - orgPath：基于账户所在组织路径配置终端节点服务白名单。
```

## 请求示例

1. 执行 `hcloud VPCEP BatchAddEndpointServicePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP BatchAddEndpointServicePermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "permission_type": "value",
    "permissions": [
      {
        "description": "value",
        "permission": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

```bash
hcloud VPCEP BatchAddEndpointServicePermissions --cli-profile=profileName --cli-jsonInput=request.json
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
      "created_at": "2022-06-16T10:03:27Z",
      "description": "test",
      "id": "ab42a58b-6f8e-43b3-9400-aaf0e393ee0d",
      "permission": "iam:domain::4dbb0ce8766f44a9bfd08ccf8fc02397"
    },
    {
      "created_at": "2022-06-16T10:03:27Z",
      "description": "",
      "id": "dfaaeff1-858d-4631-83c4-be3548a07935",
      "permission": "*"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
