# ShowAvailabilityZones

查询CDM集群的所有可用区。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/regions/{{region_id}}/availability_zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region_id
    required    string    path    区域ID。
```

## 请求示例

```bash
hcloud CDM ShowAvailabilityZones --cli-profile=profileName --project_id=value --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  regionId
    string    区域ID。
  defaultAZ
    string    默认可用区。
  availableZones.[N].availableZoneId
    string    可用区ID。
  availableZones.[N].availableZoneName
    string    可用区名称。
  availableZones.[N].availableZoneCode
    string    可用区码。
  availableZones.[N].azStatus
    string    可用区状态。
  availableZones.[N].type
    string    可用区类型。
  availableZones.[N].tags
    object    可用区tag。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availableZones": [
    {
      "availableZoneCode": "xxx-xxx-xxx",
      "availableZoneId": "xxx-xxx-xxx",
      "availableZoneName": "xxx-xxx-xxx",
      "azStatus": "Available",
      "tags": null,
      "type": null
    }
  ],
  "defaultAZ": "xxx-xxx-xxx",
  "regionId": "xxx-xxx-xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
