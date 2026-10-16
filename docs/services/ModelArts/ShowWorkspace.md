# ShowWorkspace

查询工作空间详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkspace --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  grants.[N].user_id
    string    IAM用户ID。此参数与user_name必填一个。两者都填优先使用user_id。
  grants.[N].user_name
    string    IAM用户名称。此参数与user_id必填一个。
  grants.[N].user_type
    string    参数解释：
    授权用户类型。
    约束限制：
    如果是联邦用户或者委托用户的话必填。
    取值范围：
    IAM:IAM用户,
    FEDERATE：联邦用户,
    AGENCY：委托用户。
    默认取值：
    IAM。
  owner
    string    创建者名称。
  auth_type
    string    授权类型。可选值有PUBLIC、PRIVATE、INTERNAL。默认值为PUBLIC。
    - PUBLIC：租户内部公开访问。
    - PRIVATE：仅创建者和主账号可访问。
    - INTERNAL：创建者、主账号、指定IAM子账号可访问，需要与grants参数配合使用。
  enterprise_project_id
    string    企业项目ID。
  update_time
    integer    最后修改时间，UTC。
  create_time
    integer    创建时间，UTC。
  enterprise_project_name
    string    企业项目名称。
  name
    string    工作空间名称。长度限制为4-64字符[，支持中文、大小写字母、数字、中划线和下划线](tag:hc,hk)。同时'default'为系统预留的默认工作空间名称，用户无法自己创建名为'default'的工作空间。
  description
    string    工作空间描述，默认为空。长度限制为0-256字符。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": "INTERNAL",
  "create_time": 1470000020000,
  "description": "",
  "enterprise_project_id": "***b0091-887f-4839-9929-cbc884f1e***",
  "enterprise_project_name": "test-eps",
  "grants": [
    {
      "user_id": "***55d2cd53b4x458ea878e7dcb85***",
      "user_name": "test-iam-user"
    }
  ],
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
