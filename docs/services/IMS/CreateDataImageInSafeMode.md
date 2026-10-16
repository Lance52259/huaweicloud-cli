# CreateDataImageInSafeMode

使用上传至OBS桶中的外部数据卷镜像文件制作数据镜像。作为异步接口，调用成功，只是说明后台收到了制作请求，镜像是否制作成功需要通过异步任务查询接口查询该任务的执行状态。具体请参考异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/dataimages/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_url
    required    string    body    OBS桶中外部镜像文件地址。格式为<OBS桶名>:<OBS镜像文件名称>。 此处的OBS桶和镜像文件的存储类别必须是OBS标准存储。
  --min_disk
    required    integer    body    最小数据盘大小。取值范围40-2048GB。
  --name
    required    string    body    镜像名称。
  --cmk_id
    optional    string    body    创建加密镜像的用户主密钥，具体取值请参考《密钥管理服务用户指南》获取。
  --description
    optional    string    body    镜像描述信息。_description参数说明请参考镜像属性。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目；取值为UUID，表示属于该UUID对应的企业项目。
  --image_tags.[N].key
    optional    string    body    标签key值
  --image_tags.[N].value
    optional    string    body    标签value值
  --os_type
    optional    string    body    操作系统类型。只能是Windows、Linux二者之一，默认Linux。
  --tags.[N]
    optional    array<string>    body    镜像标签列表。默认为空。
    tags和image_tags只能使用一个。
```

## 请求示例

1. 执行 `hcloud IMS CreateDataImageInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CreateDataImageInSafeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cmk_id": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "image_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "image_url": "value",
    "min_disk": 1,
    "name": "value",
    "os_type": "value",
    "tags": [
      {}
    ]
  }
}
```

```bash
hcloud IMS CreateDataImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
