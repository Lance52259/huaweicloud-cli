# UpdateWorkspace

修改工作空间。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  --auth_type
    optional    string    body    授权类型。可选值有PUBLIC、PRIVATE、INTERNAL。默认值为PUBLIC。
    - PUBLIC：租户内部公开访问。
    - PRIVATE：仅创建者和主账号可访问。
    - INTERNAL：创建者、主账号、指定IAM子账号可访问，需要与grants参数配合使用。
  --description
    optional    string    body    工作空间描述，默认为空。长度限制为0-256字符。
  --grants.[N].user_id
    optional    string    body    IAM用户ID。此参数与user_name必填一个。两者都填优先使用user_id。
  --grants.[N].user_name
    optional    string    body    IAM用户名称。此参数与user_id必填一个。
  --grants.[N].user_type
    optional    string    body    参数解释：
    授权用户类型。
    约束限制：
    如果是联邦用户或者委托用户的话必填。
    取值范围：
    IAM:IAM用户,
    FEDERATE：联邦用户,
    AGENCY：委托用户。
    默认取值：
    IAM。
  --name
    optional    string    body    工作空间名称。长度限制为4-64字符[，支持中文、大小写字母、数字、中划线和下划线](tag:hc,hk)。同时'default'为系统预留的默认工作空间名称，用户无法自己创建名为'default'的工作空间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "internal",
    "description": "It's a test project",
    "grants": [
      {
        "user_id": "string",
        "user_name": "string",
        "user_type": "string"
      }
    ],
    "name": "test-workspace"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workspace_id": "***05d1a553b4e188ea878e7dcb85***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
