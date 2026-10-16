# AddOrRemoveServicePermissions

批量添加或移除当前用户下终端节点服务的白名单。
说明
本账号默认在自身用户的终端节点服务的白名单中。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --action
    required    string    body    要执行的操作。
    add/remove。
  --permissions.[N]
    required    array<string>    body    可连接的用户domian_id或者org_path。
  --permission_type
    optional    string    body    终端节点服务白名单类型。
     - domainId：基于账户ID配置终端节点服务白名单。
     - orgPath：基于账户所在组织路径配置终端节点服务白名单。
```

## 请求示例

1. 执行 `hcloud VPCEP AddOrRemoveServicePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP AddOrRemoveServicePermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "permission_type": "value",
    "permissions": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

```bash
hcloud VPCEP AddOrRemoveServicePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    IPV4或CIDR。
  permission_type
    string    终端节点服务白名单类型。
     - domainId：基于账户ID配置终端节点服务白名单。
     - orgPath：基于账户所在组织路径配置终端节点服务白名单。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    "iam:domain::5fc973eea581490997e82ea11a1d0101",
    "iam:domain::5fc973eea581490997e82ea11a1d0102"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
