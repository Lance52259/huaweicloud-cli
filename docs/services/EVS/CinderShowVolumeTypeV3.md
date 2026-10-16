# CinderShowVolumeTypeV3

查询单个云硬盘类型的详细信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/types/{{type_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type_id
    required    string    path    -
```

## 请求示例

```bash
hcloud EVS CinderShowVolumeTypeV3 --cli-profile=profileName --project_id=value --type_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume_type.id
    string    云硬盘类型的ID。
  volume_type.name
    string    云硬盘类型名称。
  volume_type.extra_specs.RESKEY:availability_zones
    string    支持当前云硬盘类型的可用区列表，列表的元素以逗号分隔。
  volume_type.extra_specs.availability-zone
    string    预留属性。
  volume_type.extra_specs.os-vendor-extended:sold_out_availability_zones
    string    当前云硬盘类型已售罄的可用区列表，列表的元素以逗号分隔。
  volume_type.extra_specs.volume_backend_name
    string    预留属性。
  volume_type.extra_specs.HW:availability_zone
    string    预留属性。
  volume_type.description
    string    云硬盘类型的描述信息。
  volume_type.qos_specs_id
    string    预留属性。
  volume_type.is_public
    boolean    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume_type": {
    "description": null,
    "extra_specs": {
      "RESKEY:availability_zones": "az-dc-1,az-dc-2",
      "availability-zone": "az-dc-1",
      "os-vendor-extended:sold_out_availability_zones": "az-dc-2",
      "volume_backend_name": "SATA"
    },
    "id": "ea6e3c13-aac5-46e0-b280-745ed272e662",
    "is_public": true,
    "name": "SATA",
    "qos_specs_id": null
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
