# CreateCloudStorage

创建项目配置关联，目前仅支持关联项目配置。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --project_config_cluster_group_id_list.[N].cluster_group_id
    optional    string    body    集群ID
  --project_config_cluster_group_id_list.[N].project_config_id
    optional    string    body    项目配置ID
```

## 请求示例

```bash
hcloud WorkspaceApp CreateCloudStorage --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
