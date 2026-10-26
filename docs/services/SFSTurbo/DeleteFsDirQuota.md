# DeleteFsDirQuota

删除目标文件夹配额。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-quota`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --path
    required    string    body    合法的已存在的目录的全路径
```

## 请求示例

```bash
hcloud SFSTurbo DeleteFsDirQuota --cli-profile=profileName --project_id=value --share_id=value --path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0102",
  "errMsg": "Path is not directory"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
