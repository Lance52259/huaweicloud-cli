# ImportPolicyGroups

以xml文件形式导入策略组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/policy-groups/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    optional    file    formData    导入策略组xml文件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ImportPolicyGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ImportPolicyGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ImportPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
