# CreateUserGroup

该接口用于创建用户组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_name
    required    string    body    用户组名称。
  --platform_type
    required    string    body    用户组类型。
    * AD： AD域用户组
    * LOCAL： 本地liteAs用户组
  --description
    optional    string    body    用户组描述。
```

## 请求示例

```bash
hcloud Workspace CreateUserGroup --cli-profile=profileName --project_id=value --group_name=value --platform_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
