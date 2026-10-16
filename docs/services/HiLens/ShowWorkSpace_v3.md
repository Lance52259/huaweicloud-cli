# ShowWorkSpace

获取指定workspace_id的工作空间详情，包括创建时间，描述，创建者等信息

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id
```

## 请求示例

```bash
hcloud HiLens ShowWorkSpace/v3 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间id
  ma_workspace_id
    string    对应的Modelarts工作空间的id
  project_id
    string    项目ID
  name
    string    工作空间名称
  description
    string    工作空间描述
  enterprise_project_id
    string    企业项目ID
  enterprise_project_name
    string    企业项目名称
  create_time
    integer    创建时间
  update_time
    integer    更新时间
  owner
    string    创建者
  user_id
    string    创建者的USER_ID
  used_flag
    string    正在被使用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1598094655508,
  "description": null,
  "enterprise_project_id": "0",
  "enterprise_project_name": "default",
  "ma_workspace_id": null,
  "name": "default",
  "owner": "EI_HiLens_z00382034_01",
  "project_id": "fff47e1722f94c4e98531bae56821372",
  "update_time": 1598094655508,
  "used_flag": null,
  "user_id": "19a1ef99f8ed4d4ab38be5085adaf84a",
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
