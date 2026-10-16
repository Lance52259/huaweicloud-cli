# ShowPolicyAndInstanceQuota

根据伸缩组ID查询指定弹性伸缩组下的伸缩策略和伸缩实例的配额总数及已使用配额数。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/quotas/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
```

## 请求示例

```bash
hcloud AS ShowPolicyAndInstanceQuota --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    查询配额的类型。
  quotas.resources.[N].used
    integer    已使用的配额数量。
  quotas.resources.[N].quota
    integer    配额总数量。
  quotas.resources.[N].max
    integer    配额上限。
  quotas.resources.[N].min
    integer    配额下限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 50,
        "quota": 50,
        "type": "scaling_Policy",
        "used": 2
      },
      {
        "max": 1000,
        "quota": 200,
        "type": "scaling_Instance",
        "used": 0
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
