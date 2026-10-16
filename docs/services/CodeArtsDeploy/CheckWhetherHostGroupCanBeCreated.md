# CheckWhetherHostGroupCanBeCreated

判断当前用户在项目下是否有权限创建主机集群。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/host-groups/creatable/{{project_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsDeploy CheckWhetherHostGroupCanBeCreated --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  can_created
    boolean    是否有创建主机集群权限，true 有权限 false 无权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_created": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
