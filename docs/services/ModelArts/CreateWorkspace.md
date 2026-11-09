# CreateWorkspace

创建工作空间（"default"为系统预留的默认工作空间名称，不能使用）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    工作空间名称。长度限制为4-64字符[，支持中文、大小写字母、数字、中划线和下划线](tag:hc,hk)。同时'default'为系统预留的默认工作空间名称，用户无法自己创建名为'default'的工作空间。
  --auth_type
    optional    string    body    授权类型。可选值有PUBLIC、PRIVATE、INTERNAL。默认值为PUBLIC。
    - PUBLIC：租户内部公开访问。
    - PRIVATE：仅创建者和主账号可访问。
    - INTERNAL：创建者、主账号、指定IAM子账号可访问，需要与grants参数配合使用。
  --description
    optional    string    body    工作空间描述，默认为空。长度限制为0-256字符。
  --enterprise_project_id
    optional    string    body    企业项目ID。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "internal",
    "description": "It's a test project",
    "enterprise_project_id": "10eb0091-887f-4839-9929-cbc884f1e20e",
    "grants": [
      {
        "user_id": "string",
        "user_name": "my_iam_user",
        "user_type": "string"
      }
    ],
    "name": "test-workspace"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  owner
    string    创建者名称。
  auth_type
    string    授权类型。默认值为PUBLIC。PUBLIC：租户内部公开访问。PRIVATE：仅创建者和主账号可访问。INTERNAL：创建者、主账号、指定IAM子账号可访问，需要与grants参数配合使用。
  enterprise_project_id
    string    企业项目ID。
  update_time
    integer    最后修改时间，UTC。
  create_time
    integer    创建时间，UTC。
  enterprise_project_name
    string    企业项目名称。
  name
    string    工作空间名称。
  description
    string    工作空间描述。
  id
    string    工作空间ID，系统生成的32位UUID，不带橫线。
  status
    string    工作空间状态。
    - CREATE_FAILED：创建失败。
    - NORMAL：状态正常。
    - DELETING：正在删除。
    - DELETE_FAILED：删除失败。
  status_info
    string    状态描述，默认为空。该字段会补充显示状态的详细信息。如删除失败时，可通过该字段查看删除失败的原因。
  grants.[N].user_id
    string    用户ID,此参数与user_name必填一个。两者都填优先使用user_id。
  grants.[N].user_name
    string    IAM用户名称。此参数与user_id必填一个。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": "public",
  "create_time": 1470000020000,
  "description": "It is a test project'",
  "enterprise_project_id": "***b0091-887f-4839-9929-cbc884f1e***",
  "enterprise_project_name": "test-eps",
  "id": "**d05d1a553b4e188ea878e7dcb85e**",
  "name": "test-workspace",
  "owner": "testUser",
  "status": "NORMAL",
  "status_info": "",
  "update_time": 1470000030000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
