# ListHourPackagesType

该接口用于查询可订购小时包类型。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/products/hour-packages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_resource_spec_code
    optional    string    query    小时包对应的按需桌面的资源规格编码。
  --limit
    optional    integer    query    每页数量，范围0-1000，默认1000。
  --offset
    optional    integer    query    偏移量，默认0。
  --resource_spec_code
    optional    string    query    小时包的资源规格编码。
```

## 请求示例

1. 执行 `hcloud Workspace ListHourPackagesType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListHourPackagesType --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_resource_spec_code": "value",
    "limit": 1,
    "offset": 1,
    "resource_spec_code": "value"
  }
}
```

```bash
hcloud Workspace ListHourPackagesType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hour_packages.[N].cloud_service_type
    string    资源所属云服务类型编码。
  hour_packages.[N].resource_type
    string    资源类型。
  hour_packages.[N].resource_spec_code
    string    小时包的资源规格编码。
  hour_packages.[N].desktop_resource_spec_code
    string    小时包对应的按需桌面的资源规格编码。
  hour_packages.[N].descriptions.zh_cn
    string    中文描述。
  hour_packages.[N].descriptions.en_us
    string    英文描述。
  hour_packages.[N].package_duration
    integer    套餐可使用时长，单位：小时。
  hour_packages.[N].domain_ids.[N]
    array<string>    该产品套餐支持的专有域id（domainId）。
  hour_packages.[N].status
    string    产品状态，normal：正常、sellout：售空、abandon：下线。
  total_count
    integer    云桌面支持的可用分区列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hour_packages": [
    {
      "cloud_service_type": "string",
      "descriptions": {
        "en_us": "string",
        "zh_cn": "string"
      },
      "desktop_resource_spec_code": "string",
      "domain_ids": [
        "string"
      ],
      "package_duration": 0,
      "resource_spec_code": "string",
      "resource_type": "string",
      "status": "normal"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
