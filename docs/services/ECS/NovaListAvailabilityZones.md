# NovaListAvailabilityZones

查询可用域列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-availability-zone`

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
hcloud ECS NovaListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availabilityZoneInfo.[N].hosts.[N]
    array<string>    该字段的值为null。
  availabilityZoneInfo.[N].zoneName
    string    可用域的名称。
  availabilityZoneInfo.[N].zoneState.available
    boolean    可用域状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availabilityZoneInfo": [
    {
      "hosts": null,
      "zoneName": "az1.dc1",
      "zoneState": {
        "available": true
      }
    },
    {
      "hosts": null,
      "zoneName": "vmware.az1",
      "zoneState": {
        "available": true
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
