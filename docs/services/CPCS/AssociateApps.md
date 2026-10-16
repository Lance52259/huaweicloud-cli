# AssociateApps

创建密码服务集群与应用绑定关系

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/associate-apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    body    所需要绑定的应用ID
  --cluster_id
    required    string    body    所需要绑定的集群ID
```

## 请求示例

```bash
hcloud CPCS AssociateApps --cli-profile=profileName --project_id=value --app_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群id
  app_id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcc4",
  "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
