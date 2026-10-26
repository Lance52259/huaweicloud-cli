# ResetUserProfile

重置userprofile，初始化或重置并备份userprofile，输入ori_name时将ori_name备份重置到AppData目录，不输入时为初始化重置

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/actions/reset-userprofile`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_storage_assignment_id
    required    string    body    id。
  --ori_name
    optional    string    body    重置文件名称
```

## 请求示例

```bash
hcloud WorkspaceApp ResetUserProfile --cli-profile=profileName --project_id=value --cloud_storage_assignment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
