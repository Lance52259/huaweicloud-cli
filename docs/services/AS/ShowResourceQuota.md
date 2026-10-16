# ShowResourceQuota

查询指定租户下的弹性伸缩组、伸缩配置、伸缩带宽策略、伸缩策略和伸缩实例的配额总数及已使用配额数。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/quotas`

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
hcloud AS ShowResourceQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    查询配额的类型。scaling_Group：伸缩组配额。scaling_Config：伸缩配置配额。scaling_Policy：伸缩策略配额。scaling_Instance：伸缩实例配额。bandwidth_scaling_policy：伸缩带宽策略配额。
  quotas.resources.[N].used
    integer    已使用的配额数量。当type为scaling_Policy和scaling_Instance时，该字段为保留字段，返回-1。可通过查询弹性伸缩策略和伸缩实例配额查询指定弹性伸缩组下的弹性伸缩策略和伸缩实例已使用的配额数量。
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
        "quota": 25,
        "type": "scaling_Group",
        "used": 2
      },
      {
        "max": 200,
        "quota": 100,
        "type": "scaling_Config",
        "used": 3
      },
      {
        "max": 50,
        "quota": 50,
        "type": "scaling_Policy",
        "used": -1
      },
      {
        "max": 1000,
        "quota": 200,
        "type": "scaling_Instance",
        "used": -1
      },
      {
        "max": 100,
        "quota": 10,
        "type": "bandwidth_scaling_policy",
        "used": 1
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
