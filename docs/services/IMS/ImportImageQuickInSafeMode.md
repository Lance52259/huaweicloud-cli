# ImportImageQuickInSafeMode

使用上传至OBS桶中的超大外部镜像文件制作私有镜像，目前仅支持RAW或ZVHD2格式镜像文件。且要求镜像文件大小不能超过1TB。
由于快速导入功能要求提前转换镜像文件格式为RAW或ZVHD2格式，因此镜像文件小于128GB时推荐您优先使用常规的创建私有镜像的方式。
作为异步接口，调用成功，只是说明后台收到了制作请求，镜像是否制作成功需要通过异步任务查询接口查询该任务的执行状态，具体请参考异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/quickimport/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_url
    required    string    body    OBS桶中外部镜像文件地址。在使用OBS桶的外部镜像文件制作镜像时生效且为必选字段。格式为<OBS桶名>:<OBS镜像文件名称>。注意：此处的OBS桶和镜像文件的存储类别必须是OBS标准存储。
  --min_disk
    required    integer    body    最小系统盘大小。在使用OBS桶的外部镜像文件制作镜像时生效且为必选字段。取值为1至1024GB。
  --name
    required    string    body    镜像名称
  --os_version
    required    string    body    操作系统版本。使用上传至OBS桶中的外部镜像文件制作镜像时生效
  --architecture
    optional    string    body    镜像的架构类型。取值包括：
    x86
    arm
    默认使用“x86”。
  --description
    optional    string    body    镜像描述信息。_description参数说明请参考镜像属性。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。
    取值为0或无该值，表示属于default企业项目。
    取值为UUID，表示属于该UUID对应的企业项目。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
  --hw_firmware_type
    optional    string    body    云主机云服务器的启动方式。目前支持：
    bios：表示bios引导启动。
    uefi：表示uefi引导启动。
  --image_tags.[N].key
    optional    string    body    标签的键
  --image_tags.[N].value
    optional    string    body    标签的值
  --license_type
    optional    string    body    操作系统使用的许可证类型。取值范围：
    platform：华为云官方许可证
    byol：自带许可证（Bring Your Own License）
    目前仅Windows操作系统支持设置该参数。
  --os_type
    optional    string    body    操作系统版本。
    创建数据盘镜像时该参数取值为Linux或Windows，默认Linux。
  --tags.[N]
    optional    array<string>    body    镜像标签列表。默认为空。
    tags和image_tags只能使用一个。
  --type
    optional    string    body    制作的镜像类型。系统盘镜像为ECS/BMS，数据盘镜像为DataImage.
    制作数据盘镜像时该参数必选.
```

## 请求示例

1. 执行 `hcloud IMS ImportImageQuickInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ImportImageQuickInSafeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "architecture": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "hw_firmware_type": "value",
    "image_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "image_url": "value",
    "license_type": "value",
    "min_disk": 1,
    "name": "value",
    "os_type": "value",
    "os_version": "value",
    "tags": [
      {}
    ],
    "type": "value"
  }
}
```

```bash
hcloud IMS ImportImageQuickInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8a12fc664fb4daa3014fb4e581380005"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
