# ListAvailabilityZones

该接口用于查询云桌面支持的可用分区列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/availability-zones`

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
hcloud Workspace ListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones.[N].availability_zone
    string    可用分区编码。
  availability_zones.[N].display_name
    string    可用分区名称。
  availability_zones.[N].i18n.{*}
    string    可用分区国际化信息。
  availability_zones.[N].sold_out.products.[N]
    array<string>    售罄产品ID列表。
  availability_zones.[N].product_ids.[N]
    array<string>    指定当前分区下自定义支持的产品ID列表，如果为空则支持所有套餐。
  availability_zones.[N].visible
    boolean    是否可见。
  availability_zones.[N].default_availability_zone
    boolean    是否默认可用分区。
  total_count
    integer    云桌面支持的可用分区列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": [
    {
      "availability_zone": "string",
      "default_availability_zone": true,
      "display_name": "string",
      "product_ids": [
        "string"
      ],
      "sold_out": {},
      "visible": true
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
