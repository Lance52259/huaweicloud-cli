# DeleteResScene

该接口用于删除场景，删除之后不能恢复，请您谨慎操作。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`DELETE /v2.0/{{project_id}}/workspaces/{{workspace_id}}/scenes/{{scene_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scene_id
    required    string    path    场景id。
  --workspace_id
    required    string    path    工作空间id。
```

## 请求示例

```bash
hcloud RES DeleteResScene --cli-profile=profileName --project_id=value --scene_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
