# ListSharerProducts

该接口用于查询协同套餐列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/products/sharer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    optional    string    query    周期套餐标识。0表示包周期，1表示按需, 6表示一次性计费。
  --is_gpu
    optional    integer    query    是否是GPU套餐。1表示GPU套餐，0表示非GPU套餐，默认null查询所有类型。
  --limit
    optional    integer    query    每页数量，范围0-100，默认100。
  --offset
    optional    integer    query    偏移量，默认0。
  --package_type
    optional    string    query    套餐系列。user_sharer表示用户协同套餐，desktop_sharer表示桌面协同套餐。
  --product_id
    optional    string    query    产品ID。
  --share_space_size
    optional    string    query    协同方数。该套餐支持的最大协同人数。
```

## 请求示例

1. 执行 `hcloud Workspace ListSharerProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListSharerProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "is_gpu": 1,
    "limit": 1,
    "offset": 1,
    "package_type": "value",
    "product_id": "value",
    "share_space_size": "value"
  }
}
```

```bash
hcloud Workspace ListSharerProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  products.[N].product_id
    string    产品ID。
  products.[N].is_gpu
    boolean    是否是GPU类型的规格。
  products.[N].descriptions
    string    产品描述。
  products.[N].charge_mode
    string    周期套餐标识。0表示包周期，1表示按需, 6表示一次性计费。
  products.[N].resource_type
    string    资源规格。
  products.[N].cloud_service_type
    string    云服务编码。
  products.[N].package_type
    string    套餐类型。
    - user_sharer：用户协同套餐
    - desktop_sharer: 桌面协同套餐
  products.[N].name.{*}
    string    产品名称<语言，各语言对应的产品名>。
  products.[N].share_space_size
    integer    协同方数。该套餐支持的最大协同人数。
  total_count
    integer    对象总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "descriptions": "协同资源|6方|标准版。",
      "is_gpu": true,
      "package_type": "desktop_sharer",
      "product_id": "workspace.collaborativedesktop.6party.standard",
      "resource_type": "hws.resource.type.collaborativedesktop",
      "share_space_size": "6"
    },
    {
      "charge_mode": "6",
      "cloud_service_type": "hws.service.type.vdi",
      "descriptions": "协同参与方订阅|1用户。",
      "package_type": "user_sharer",
      "product_id": "workspace.collaborativedesktop.collabpartsubusers.1",
      "resource_type": "hws.resource.type.collaborativedesktop"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
