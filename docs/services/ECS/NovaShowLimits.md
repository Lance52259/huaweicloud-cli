# NovaShowLimits

查询租户配额限制。

租户只能查询自己的配额限制，不能查询其他租户的配额限制。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/limits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
```

## 请求示例

```bash
hcloud ECS NovaShowLimits --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limits.rate.[N]
    array<string>    值为空列表。
  limits.absolute.maxServerMeta
    string    云服务器元数据数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.maxPersonality
    string    注入文件数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.totalServerGroupsUsed
    string    已使用的云服务器组数量。
  limits.absolute.maxImageMeta
    string    镜像元数据数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.maxPersonalitySize
    string    注入文件大小限制。
    
    值为“-1”时，表示无大小限制。
  limits.absolute.maxTotalRAMSize
    string    总内存大小限制。
    
    值为“-1”时，表示无大小限制。
  limits.absolute.maxTotalKeypairs
    string    keypair数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.maxSecurityGroupRules
    string    安全组规则数量限制。
    
    值为“-1”时，表示无数量限制。
    
    在微版本2.35后不支持。
  limits.absolute.maxServerGroups
    string    云服务器组数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.totalCoresUsed
    string    已使用的核数。
  limits.absolute.totalRAMUsed
    string    已使用的内存大小。
  limits.absolute.maxSecurityGroups
    string    安全组数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.totalInstancesUsed
    string    已使用的弹性云服务器数量。
  limits.absolute.totalSecurityGroupsUsed
    string    已使用的安全组数量。
  limits.absolute.maxTotalFloatingIps
    string    浮动IP数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.totalFloatingIpsUsed
    string    已使用的浮动IP数量。
  limits.absolute.maxTotalInstances
    string    云服务器数量限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.maxTotalCores
    string    总核数限制。
    
    值为“-1”时，表示无数量限制。
  limits.absolute.maxServerGroupMembers
    string    云服务器组成员数量限制。
    
    值为“-1”时，表示无数量限制。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limits": {
    "absolute": {
      "maxImageMeta": 128,
      "maxPersonality": 5,
      "maxPersonalitySize": 10240,
      "maxSecurityGroupRules": 20,
      "maxSecurityGroups": 10,
      "maxServerGroupMembers": -1,
      "maxServerGroups": -1,
      "maxServerMeta": 128,
      "maxTotalCores": 20480,
      "maxTotalFloatingIps": 10,
      "maxTotalInstances": 2048,
      "maxTotalKeypairs": -1,
      "maxTotalRAMSize": 25165824,
      "totalCoresUsed": 0,
      "totalFloatingIpsUsed": 0,
      "totalInstancesUsed": 0,
      "totalRAMUsed": 0,
      "totalSecurityGroupsUsed": 0,
      "totalServerGroupsUsed": 0
    },
    "rate": []
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
