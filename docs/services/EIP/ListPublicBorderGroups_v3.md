# ListPublicBorderGroups

查询公共池分组列表，包含名称和位置信息

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/public-border-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields
    optional    string    query    显示，形式为"fields=id&fields=name&..."
     支持字段：publicip_pools/public_border_group
```

## 请求示例

```bash
hcloud EIP ListPublicBorderGroups/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  public_border_groups.[N].publicip_pools.[N]
    array<string>    公共池名称
  public_border_groups.[N].public_border_group
    string    分组：中心还是边缘
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "public_border_groups": [
    {
      "public_border_group": "center",
      "publicip_pools": [
        "5_bgp",
        "5_sbgp"
      ]
    },
    {
      "public_border_group": "az345",
      "publicip_pools": [
        "5_az345bgp"
      ]
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
