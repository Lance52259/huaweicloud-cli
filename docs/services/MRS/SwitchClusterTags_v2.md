# SwitchClusterTags

对已有集群启用或关闭集群默认标签。开启后，集群内节点会打上集群默认标签。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/tags/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。
  --action
    required    string    body    操作类型，支持创建和删除
```

## 请求示例

```bash
hcloud MRS SwitchClusterTags/v2 --cli-profile=profileName --project_id=value --cluster_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MRS.00000000",
  "error_msg": "标签配额不足"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
