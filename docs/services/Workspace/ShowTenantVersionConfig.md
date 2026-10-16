# ShowTenantVersionConfig

查询版本详情

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/version-config/{{version_config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_config_id
    required    string    path    版本配置ID
```

## 请求示例

```bash
hcloud Workspace ShowTenantVersionConfig --cli-profile=profileName --project_id=value --version_config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    租户版本配置ID
  project_id
    string    项目ID
  version_config_id
    string    关联版本配置表ID
  custom_release_note
    string    自定义版本说明
  release_note
    string    更新说明
  version_download_url
    string    版本下载地址
  created_at
    string    创建时间
  updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2024-01-01T00:00:00",
  "custom_release_note": "自定义描述信息",
  "id": "tvc_001",
  "project_id": "tenant001",
  "release_note": "更新说明",
  "updated_at": "2024-01-01T00:00:00",
  "version_config_id": "vc_001",
  "version_download_url": "https://example.com/download"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
