# ShowPlatformManaged

获取行管信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/siem/cloud-logs/managers`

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
hcloud SecMaster ShowPlatformManaged/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    创建时间.
  dw_region
    string    区域.
  platform_managed_domain_id
    string    平台租户ID.
  publish_status
    string    发布状态.
  tenant_managed_domain_id
    string    业务租户ID.
  update_time
    integer    更新时间.
  whitelist
    boolean    是否在白名单中.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1767006589268,
  "dw_region": "test_region",
  "publish_status": "PROD",
  "tenant_managed_domain_id": "0000000000000000000000000000",
  "update_time": 1767013804231,
  "whitelist": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
