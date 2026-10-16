# BindAppWarehouseBucket

添加用户应用仓库桶及桶授权，用于租户自定义桶。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-warehouse/bucket`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bucket_name
    optional    string    body    桶名称,名称需满足如下规则:
    3～63个字符，数字或字母开头，支持小写字母、数字、“-”、“.”。
    禁止使用IP地址。
    禁止以“-”或“.”开头及结尾。
    禁止两个“.”相邻（如：“my..bucket”）。
    禁止“.”和“-”相邻（如：“my-.bucket”和“my.-bucket”）。
```

## 请求示例

```bash
hcloud WorkspaceApp BindAppWarehouseBucket --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
