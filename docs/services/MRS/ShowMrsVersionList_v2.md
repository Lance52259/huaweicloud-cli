# ShowMrsVersionList

展示MRS版本列表

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/metadata/versions`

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
hcloud MRS ShowMrsVersionList/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_versions.[N]
    array<string>    可用集群版本列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"cluster_versions\": [\n        \"MRS 1.9.2\",\n        \"MRS 3.1.0\",\n        \"MRS 3.1.2-LTS.3\",\n        \"MRS 3.1.5\",\n        \"MRS 3.2.0-LTS.1\"\n    ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
