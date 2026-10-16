# ListMarketImages

获取云市场镜像列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/market-images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_ids
    required    array<string>    query    镜像id，支持传1到100个。
```

## 请求示例

1. 执行 `hcloud Workspace ListMarketImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListMarketImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListMarketImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  images.[N].image_id
    string    镜像id。
  images.[N].min_disk
    integer    镜像运行需要的最小磁盘容量，单位为GB。取值为40～1024GB。
  images.[N].created_at
    string    创建时间，格式为UTC时间，yyyy-MM-ddTHH:mm:ssZ。
  images.[N].image_size
    string    镜像文件的大小，单位为字节。
  images.[N].updated_at
    string    更新时间，格式为UTC时间，yyyy-MM-ddTHH:mm:ssZ。
  images.[N].product_code
    string    市场镜像的产品ID。
  images.[N].max_ram
    string    镜像支持的最大内存，单位为MB。取值可以参考云服务器规格限制，一般不设置。
  images.[N].market_resource_type_code
    string    云市场资源类型编码。
  images.[N].min_ram
    integer    镜像运行需要的最小内存，单位为MB。参数取值依据弹性云服务器的规格限制，默认设置为0。
  images.[N].os_type
    string    操作系统类型，目前取值Linux， Windows，Other。
  images.[N].image_type
    string    镜像类型，目前支持以下类型： 公共镜像：gold 私有镜像：private 共享镜像：shared。
  images.[N].tags.[N]
    array<string>    镜像标签列表。
  images.[N].platform
    string    镜像平台分类。
  images.[N].os_bit
    string    操作系统位数，一般取值为“32”或者“64”。
  images.[N].os_version
    string    操作系统具体版本。
  images.[N].name
    string    镜像名称。
  images.[N].market_service_type_code
    string    云市场服务类型编码。
  images.[N].status
    string    镜像状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    {
      "created_at": "2023-09-21T01:12:11Z",
      "image_id": "string",
      "image_size": "string",
      "image_type": "string",
      "market_resource_type_code": "string",
      "market_service_type_code": "string",
      "max_ram": "string",
      "min_disk": 0,
      "min_ram": 0,
      "name": "string",
      "os_bit": "string",
      "os_type": "string",
      "os_version": "string",
      "platform": "string",
      "product_code": "string",
      "status": "string",
      "tags": [
        "string"
      ],
      "updated_at": "2023-09-21T12:00:44Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
