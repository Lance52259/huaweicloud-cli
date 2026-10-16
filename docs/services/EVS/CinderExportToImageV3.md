# CinderExportToImageV3

将系统盘或数据盘的数据导出为IMS镜像，导出的镜像在IMS的私有镜像列表中可以查
看并使用。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST 02 /v3/{{project_id}}/volumes/{{volume_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --os-volume_upload_image.image_name
    required    string    body    云硬盘导出镜像的名称。
    
    名称的长度范围为1～128位。
    名称只能包含以下字符：大写字母、小写字母、中文、数字、特殊字符包含“-”、“.”、“_”和空格。
  --os-volume_upload_image.__os_type
    optional    string    body    云硬盘导出镜像的系统类型。目前只支持“windows”和“linux”，默认值是“linux”。
    
    说明：
    只有云硬盘的volume_image_metadata信息中无“__os_type”字段且云硬盘状态为“available”时，设置的__os_type才会生效。
    如果不传递该参数，则使用默认的“linux”值作为镜像的系统类型。
  --os-volume_upload_image.container_format
    optional    string    body    云硬盘导出镜像的容器类型。
    
    目前支持ami、ari、aki、ovf、bare。默认是bare。
  --os-volume_upload_image.disk_format
    optional    string    body    云硬盘导出镜像的格式。
    
    目前支持vhd、zvhd、zvhd2、raw、qcow2。默认是vhd。
  --os-volume_upload_image.force
    optional    boolean    body    强制导出镜像的标示，默认值是false。
    
    当force标记为false时，云硬盘处于正在使用状态时，不能强制导出镜像。
    当force标记为true时，即使云硬盘处于正在使用状态时，仍可以导出镜像。
```

## 请求示例

1. 执行 `hcloud EVS CinderExportToImageV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderExportToImageV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "os-volume_upload_image": {
      "__os_type": "value",
      "container_format": "value",
      "disk_format": "value",
      "force": true,
      "image_name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS CinderExportToImageV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  os-volume_upload_image.container_format
    string    云硬盘导出镜像的容器类型。
    
    目前支持ami、ari、aki、ovf、bare。默认是bare。
  os-volume_upload_image.disk_format
    string    云硬盘导出镜像的格式。
    
    目前支持vhd、zvhd、zvhd2、raw、qcow2。默认是vhd。
  os-volume_upload_image.display_description
    string    云硬盘描述信息。
  os-volume_upload_image.id
    string    云硬盘ID。
  os-volume_upload_image.image_id
    string    云硬盘导出镜像的ID。
  os-volume_upload_image.image_name
    string    云硬盘导出镜像的名称
  os-volume_upload_image.size
    integer    云硬盘容量。
  os-volume_upload_image.status
    string    云硬盘导出镜像后的状态，正常值为 “uploading”。
  os-volume_upload_image.updated_at
    string    云硬盘更新时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  os-volume_upload_image.volume_type.id
    string    云硬盘类型的ID。
  os-volume_upload_image.volume_type.name
    string    云硬盘类型名称。
  os-volume_upload_image.volume_type.extra_specs.RESKEY:availability_zones
    string    支持当前云硬盘类型的可用区列表，列表的元素以逗号分隔。
  os-volume_upload_image.volume_type.extra_specs.availability-zone
    string    预留属性。
  os-volume_upload_image.volume_type.extra_specs.os-vendor-extended:sold_out_availability_zones
    string    当前云硬盘类型已售罄的可用区列表，列表的元素以逗号分隔。
  os-volume_upload_image.volume_type.extra_specs.volume_backend_name
    string    预留属性。
  os-volume_upload_image.volume_type.extra_specs.HW:availability_zone
    string    预留属性。
  os-volume_upload_image.volume_type.description
    string    云硬盘类型的描述信息。
  os-volume_upload_image.volume_type.qos_specs_id
    string    预留属性。
  os-volume_upload_image.volume_type.is_public
    boolean    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "os-volume_upload_image": {
    "container_format": "bare",
    "disk_format": "vhd",
    "display_description": "",
    "id": "16369c5d-384d-4e64-b37a-56d898769362",
    "image_id": "c5333daa-fbc8-4d1d-bf79-b0567bb45d15",
    "image_name": "evs-ims-test1027",
    "size": 40,
    "status": "uploading",
    "updated_at": "2018-01-11T01:50:25.800931",
    "volume_type": {
      "created_at": "2015-05-24T14:47:22.132268",
      "deleted": false,
      "deleted_at": null,
      "description": "None",
      "extra_specs": {
        "XX:availability_zone": "kvmxen.dc1",
        "volume_backend_name": "\u003cor\u003e FusionStorage_SATA \u003cor\u003e FusionStorage_SAS \u003cor\u003e fusionstoragesata"
      },
      "id": "8247b6ed-37f0-4c48-8ef1-f0027fb332bc",
      "is_public": true,
      "name": "SATA",
      "updated_at": "2017-07-29T11:29:33.730076"
    }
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
