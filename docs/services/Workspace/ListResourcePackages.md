# ListResourcePackages

该接口用于查询按需资源包列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/products/resource-packages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的数量。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --resource_spec_code
    optional    string    query    资源包的资源规格编码。
```

## 请求示例

```bash
hcloud Workspace ListResourcePackages --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktop_resource_packages.[N].cloud_service_type
    string    云服务类型。
  desktop_resource_packages.[N].resource_type
    string    资源类型。
  desktop_resource_packages.[N].resource_spec_code
    string    资源规格编码。
  desktop_resource_packages.[N].package_type
    string    规格。
  desktop_resource_packages.[N].cpu
    string    cpu。
  desktop_resource_packages.[N].architecture
    string    产品架构：arm、x86。
  desktop_resource_packages.[N].memory
    string    内存。
  desktop_resource_packages.[N].domain_ids.[N]
    array<string>    该产品套餐支持的专有域id（domainId）。
  desktop_resource_packages.[N].name.{*}
    string    产品名称<语言，各语言对应的产品名>。
  desktop_resource_packages.[N].description.{*}
    string    产品描述<语言，各语言对应的产品名>。
  desktop_resource_packages.[N].resource_packages.[N].resource_spec_code
    string    资源规格编码。
  desktop_resource_packages.[N].resource_packages.[N].description.{*}
    string    产品描述<语言，各语言对应的产品名>。
  desktop_resource_packages.[N].resource_packages.[N].status
    string    产品状态，normal/onSell：正常、sellout：售空、abandon：下线。
  desktop_resource_packages.[N].resource_packages.[N].period_type
    string    周期类型，MONTH：月。
  desktop_resource_packages.[N].resource_packages.[N].period_value
    integer    数量，单位:月。
  desktop_resource_packages.[N].resource_packages.[N].measurement_name
    string    资源包单位，hour：小时。
  desktop_resource_packages.[N].resource_packages.[N].threshold
    integer    资源包总量。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
