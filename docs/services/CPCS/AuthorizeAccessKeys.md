# AuthorizeAccessKeys

密码服务集群授予应用访问密钥的访问权限

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/authorize-access-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    所需要绑定应用的密码集群ID
  --access_key_ids.[N]
    required    array<string>    body    需要被授权的应用访问密钥的ID列表，若需要授予应用所有访问密钥权限，则仅传入一个元素，且该元素值为“all”，如body为“{"access_key_ids": ["all"]}”
  --app_id
    required    string    body    所需要绑定的应用ID
```

## 请求示例

1. 执行 `hcloud CPCS AuthorizeAccessKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS AuthorizeAccessKeys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_key_ids": [
      {}
    ],
    "app_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS AuthorizeAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_keys.[N]
    array<string>    访问密钥ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_keys": [
    "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb3"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
