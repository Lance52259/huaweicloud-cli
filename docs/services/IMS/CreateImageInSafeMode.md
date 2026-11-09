# CreateImageInSafeMode

本接口用于制作私有镜像，支持：
- 使用云服务器制作私有镜像。
- 使用上传至OBS桶中的外部镜像文件制作私有镜像。
- 使用数据卷制作系统盘镜像。

作为异步接口，调用成功，只是说明云平台收到了制作请求，镜像是否制作成功需要通过异步任务查询接口查询该任务的执行状态，具体请参考异步任务查询。

不同场景必选参数说明：

- 使用云服务器制作镜像时的请求的必选参数：name,instance_id。
- 使用上传至OBS桶中的外部镜像文件时的请求必选参数：name,image_url,min_disk。
- 使用数据卷制作系统盘镜像时的请求必选参数：name,volume_id,os_version

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --architecture
    optional    string    body    镜像的架构类型。取值包括：
    x86
    arm
    默认使用“x86”。
    当架构类型为arm时，镜像引导方式将自动转为UEFI的引导方式。
  --cmk_id
    optional    string    body    创建加密镜像的用户主密钥，具体取值请参考《密钥管理服务用户指南》获取。
  --data_images.[N].description
    optional    string    body    数据盘描述。
  --data_images.[N].name
    optional    string    body    数据盘镜像名称。
  --data_images.[N].tags.[N]
    optional    array<string>    body    数据盘镜像标签。
  --data_images.[N].volume_id
    optional    string    body    数据盘ID。
  --description
    optional    string    body    镜像描述信息。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目。取值为UUID，表示属于该UUID对应的企业项目。
  --hw_firmware_type
    optional    string    body    云主机云服务器的启动方式。目前支持：
    bios：表示bios引导启动。
    uefi：表示uefi引导启动。
  --image_tags.[N].key
    optional    string    body    标签的键
  --image_tags.[N].value
    optional    string    body    标签的值
  --image_url
    optional    string    body    OBS桶中外部镜像文件地址。
    在使用OBS桶的外部镜像文件制作镜像时生效且为必选字段。格式为<OBS桶名>:<OBS镜像文件名称>。
  --instance_id
    optional    string    body    需要转换的云服务器ID。使用instance_id字段，从云服务器制作私有镜像时，该字段填写云服务器ID。
  --is_config
    optional    boolean    body    是否自动配置。
    取值为true或false。
    如果需要后台自动配置，取值为true，否则为false。默认取值为false。
  --is_quick_import
    optional    boolean    body    是否使用镜像文件快速导入方式，导入系统盘镜像。
    是，配置为true。
    否，配置为false。
    关于镜像文件快速导入的约束与限制请参见镜像文件快速导入。
  --max_ram
    optional    integer    body    表示镜像支持的最大内存，单位为MB。
  --min_disk
    optional    integer    body    最小系统盘大小。
    在使用OBS桶的外部镜像文件制作镜像时生效且为必选字段。取值为40～1024GB。
  --min_ram
    optional    integer    body    表示镜像支持的最小内存，单位为MB，默认为0，表示不受限制。
  --name
    optional    string    body    镜像名称
  --os_version
    optional    string    body    操作系统版本。
    使用上传至OBS桶中的外部镜像文件制作镜像时生效。
    当“is_quick_import”的值为“true”时，即使用镜像文件快速导入方式导入系统盘镜像，则该参数为必填参数。
  --tags.[N]
    optional    array<string>    body    镜像标签列表。默认为空。tags和image_tags只能使用一个。
  --type
    optional    string    body    镜像的类型。
    取值为ECS、BMS、FusionCompute、Ironic。默认使用“ECS”。
    ECS/FusionCompute：表示是ECS服务器的镜像。
    BMS/Ironic：表示是BMS服务器的镜像。
  --volume_id
    optional    string    body    数据盘的卷ID。当数据盘创建系统盘镜像时，该参数必选
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS CreateImageInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CreateImageInSafeMode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "architecture": "x86",
    "cmk_id": "string",
    "data_images": [
      {
        "description": "string",
        "name": "string",
        "tags": [
          {}
        ],
        "volume_id": "string"
      }
    ],
    "description": "云服务器制作镜像",
    "enterprise_project_id": "string",
    "hw_firmware_type": "bios",
    "image_tags": [
      {
        "key": "key1",
        "value": "value"
      }
    ],
    "image_url": "string",
    "instance_id": "877a2cda-ba63-4e1e-b95f-e67e48b6129a",
    "is_config": true,
    "is_quick_import": true,
    "max_ram": 0,
    "min_disk": 0,
    "min_ram": 0,
    "name": "ims_test",
    "os_version": "string",
    "tags": [
      {}
    ],
    "type": "ECS",
    "volume_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS CreateImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
