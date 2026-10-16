# UpdateDryRunConfig

更新组织策略试运行的配置。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/dry-run-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --policy_type
    required    string    body    试运行策略的类型名称，service_control_policy服务控制策略。
  --root_id
    required    string    body    根的唯一标识符（ID）。
  --agency_name
    optional    string    body    委托名称。Organizations服务通过此委托将试运行日志写入用户obs桶
  --bucket_name
    optional    string    body    用户桶名称。
  --bucket_prefix
    optional    string    body    用户桶的前缀。
  --region_id
    optional    string    body    用户桶所在的region。
  --status
    optional    string    body    策略试运行的开启状态。enabled：启用；disabled 禁用。
```

## 请求示例

1. 执行 `hcloud Organizations UpdateDryRunConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations UpdateDryRunConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "bucket_name": "value",
    "bucket_prefix": "value",
    "policy_type": "value",
    "region_id": "value",
    "root_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud Organizations UpdateDryRunConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "DryRunConfig": {
    "agency_name": "agency_name_string",
    "bucket_name": "scp-dry-run-log",
    "bucket_prefix": "bucket_prefix",
    "created_at": "2024-11-15T06:31:46Z",
    "policy_type": "service_control_policy",
    "region_id": "region_id",
    "root_id": "r-o1qqtqfo7xl427v7g",
    "status": "enabled",
    "updated_at": "2024-11-15T06:31:46Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
