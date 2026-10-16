# ImportPolicyGroups

以xml文件形式导入策略组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/policy-groups/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    optional    file    formData    导入策略组xml文件。
```

## 请求示例

1. 执行 `hcloud Workspace ImportPolicyGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ImportPolicyGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ImportPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_msg
    string    错误描述。
  error_detail
    string    错误详情。
  encoded_authorization_message
    string    加密后的详细拒绝原因，用户可以自行调用STS服务的decode-authorization-message接口进行解密。
  policy_group_name_list.[N].policy_group_name
    string    策略组名。
  policy_group_name_list.[N].description
    string    描述。
  failed_policy_group_name_list.[N].policy_group_name
    string    策略组名。
  failed_policy_group_name_list.[N].description
    string    描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_group_name_list": [
    {
      "description": "",
      "policy_group_name": "policyGroup_a"
    },
    {
      "description": "",
      "policy_group_name": "policyGroup_b"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
