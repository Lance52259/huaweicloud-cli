# ListVolumeType

该接口用于查询可用磁盘类型。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/volume-type`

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
hcloud WorkspaceApp ListVolumeType --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume_types.[N].resource_spec_code
    string    资源规格编码。
  volume_types.[N].volume_type
    string    磁盘类型：
    - SSD：超高IO磁盘
    - SAS：高IO磁盘
  volume_types.[N].volume_product_type
    string    磁盘产品类型：
    - workspace
  volume_types.[N].resource_type
    string    资源类型:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  volume_types.[N].cloud_service_type
    string    资源所属云服务类型编码：
    - hws.service.type.vdi
    - hws.service.type.marketplace
  volume_types.[N].name.[N].{*}
    string    磁盘中英文名称。
  volume_types.[N].volume_type_extra_specs.availability_zone
    string    该类型磁盘对应的可用分区。
  volume_types.[N].volume_type_extra_specs.sold_out_availability_zone
    string    已售罄的磁盘可用区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume_types": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "name": [
        {
          "language": "en-us",
          "value": "High IO Disk"
        },
        {
          "language": "zh-cn",
          "value": "高IO磁盘"
        }
      ],
      "resource_spec_code": "workspace.volume.high",
      "resource_type": "hws.resource.type.workspace.volume",
      "volume_product_type": "workspace",
      "volume_type": "SAS",
      "volume_type_extra_specs": {
        "availability_zone": "cn-north-5b,cn-north-5c,cn-north-5a",
        "sold_out_availability_zone": ""
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
