# BatchCheckDesktopRejoinDomain

该接口用于批量检查桌面是否支持重新加入AD域。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/batch-rejoin-domain/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    required    array<string>    body    桌面ID列表。
```

## 请求示例

1. 执行 `hcloud Workspace BatchCheckDesktopRejoinDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchCheckDesktopRejoinDomain --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchCheckDesktopRejoinDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    检查总数。
  desktops.[N].desktop_id
    string    桌面ID。
  desktops.[N].desktop_name
    string    桌面名称。
  desktops.[N].image_name
    string    镜像名称。
  desktops.[N].domain_status
    integer    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
  desktops.[N].rejoin_able
    boolean    是否可以加域。
  desktops.[N].product.product_id
    string    产品ID。
  desktops.[N].product.flavor_id
    string    产品规格ID。
  desktops.[N].product.type
    string    产品类型。
    
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
  desktops.[N].product.cpu
    string    CPU。
  desktops.[N].product.memory
    string    内存。
  desktops.[N].product.descriptions
    string    产品描述。
  desktops.[N].product.charge_mode
    string    周期套餐标识，0表示包周期，1表示按需。
  desktops.[N].product.architecture
    string    产品架构。
  desktops.[N].product.is_gpu
    boolean    是否是GPU类型的规格。
  desktops.[N].product.package_type
    string    套餐类型。
    - ultimate：尊享版
    - enterprise：企业版
    - general: 通用办公版
    - workstation: 云工作站
    - dedicated: 专属办公版
    - solver: 解算版
    - agile: 敏捷办公版
  desktops.[N].product.system_disk_type
    string    系统盘类型。
  desktops.[N].product.system_disk_size
    string    系统盘大小。
  desktops.[N].product.contain_data_disk
    boolean    套餐计费是否包含了数据盘,off-不包含。
  desktops.[N].product.resource_type
    string    资源类型。
  desktops.[N].product.cloud_service_type
    string    云服务类型。
  desktops.[N].product.volume_product_type
    string    磁盘产品类型。
  desktops.[N].product.status
    string    默认在售状态，normal代表正常，sellout代表售空，abandon代表下线。
  desktops.[N].error_code
    string    错误码。
  desktops.[N].error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktops": [
    {
      "desktop_id": "acbxxx0695-4b5c-a9a2-8xxxxd7f4999",
      "desktop_name": "test-desktop2",
      "domain_status": 2,
      "error_code": "XXXX",
      "error_msg": "xxxx",
      "image_name": "test-image2",
      "rejoin_able": true
    }
  ],
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
