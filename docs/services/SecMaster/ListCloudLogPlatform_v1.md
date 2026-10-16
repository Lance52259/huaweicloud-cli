# ListCloudLogPlatform

列出云日志资源

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/platform`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListCloudLogPlatform/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].tenant_managed_domain_id
    string    租户行管id
  result.[N].platform_managed_domain_id
    string    平台行管id
  result.[N].dw_region
    string    regionId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "dw_region": "cn1",
      "tenant_managed_domain_id": "0996e744f600f3180f34c014f001b7c0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
