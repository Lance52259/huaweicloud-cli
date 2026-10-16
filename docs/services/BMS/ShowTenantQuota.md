# ShowTenantQuota

查询该租户下，所有资源的配额信息，包括已使用配额

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/limits`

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
hcloud BMS ShowTenantQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  absolute.maxTotalInstances
    integer    裸金属服务器最大申请数量
  absolute.maxTotalCores
    integer    CPU核数最大申请数量
  absolute.maxTotalRAMSize
    integer    内存最大申请容量（单位：MB）
  absolute.maxTotalKeypairs
    integer    可以申请的SSH密钥对最大数量
  absolute.maxServerMeta
    integer    可输入元数据的最大长度
  absolute.maxPersonality
    integer    可注入文件的最大个数
  absolute.maxPersonalitySize
    integer    注入文件内容的最大长度（单位：Byte）
  absolute.maxServerGroups
    integer    服务器组的最大个数
  absolute.maxServerGroupMembers
    integer    服务器组中的最大裸金属服务器数。
  absolute.totalServerGroupsUsed
    integer    已使用的服务器组个数
  absolute.maxSecurityGroups
    integer    安全组最大使用个数。 说明：具体配额限制请以VPC配额限制为准。
  absolute.maxSecurityGroupRules
    integer    安全组中安全组规则最大的配置个数。 说明：具体配额限制请以VPC配额限制为准。
  absolute.maxTotalFloatingIps
    integer    最大的浮动IP使用个数
  absolute.maxImageMeta
    integer    镜像元数据最大的长度
  absolute.totalInstancesUsed
    integer    当前裸金属服务器使用个数
  absolute.totalCoresUsed
    integer    当前已使用CPU核数
  absolute.totalRAMUsed
    integer    当前内存使用容量（单位：MB）
  absolute.totalSecurityGroupsUsed
    integer    当前安全组使用个数
  absolute.totalFloatingIpsUsed
    integer    当前浮动IP使用个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "absolute": {
    "limit_by_flavor": [
      {
        "maxTotalInstances": -1,
        "name": "physical.s1.medium",
        "totalInstanceUsed": 0
      }
    ],
    "maxImageMeta": 128,
    "maxPersonality": 5,
    "maxPersonalitySize": 10240,
    "maxSecurityGroupRules": 20,
    "maxSecurityGroups": 10,
    "maxServerGroupMembers": 16,
    "maxServerGroups": 10,
    "maxServerMeta": 128,
    "maxTotalCores": 20480,
    "maxTotalFloatingIps": 10,
    "maxTotalInstances": 2048,
    "maxTotalKeypairs": -1,
    "maxTotalRAMSize": 25165824,
    "totalCoresUsed": 40,
    "totalFloatingIpsUsed": 0,
    "totalInstancesUsed": 21,
    "totalRAMUsed": 75776,
    "totalSecurityGroupsUsed": 1,
    "totalServerGroupsUsed": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
