# ListAz

[该接口用于查询支持的可用分区列表，按站点分类。](tag:HW)[该接口用于查询支持的可用分区列表。](tag:HCS)

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/availability-zone/summary`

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
hcloud WorkspaceApp ListAz --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  azs.{*}.[N].availability_zone
    string    可用分区编码。
  azs.{*}.[N].display_name
    string    可用分区名称。
  azs.{*}.[N].i18n.{*}.zh_cn
    string    可用分区中文名称。
  azs.{*}.[N].i18n.{*}.en_us
    string    可用分区英语名称。
  azs.{*}.[N].sold_out.products.[N]
    array<string>    售罄产品ID列表。
  azs.{*}.[N].product_ids.[N]
    array<string>    指定当前分区下自定义支持的产品ID列表，如果为空则支持所有套餐。
  azs.{*}.[N].visible
    boolean    是否可见。
  azs.{*}.[N].default_availability_zone
    boolean    是否默认可用分区。
  default_type
    string    默认站点类型：
    - CENTER
    - IES
  support_type.[N]
    array<string>    云应用支持的站点类型：
    - CENTER
    - IES
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "azs": {
    "CENTER": [
      {
        "availability_zone": "cn-north-7a",
        "default_availability_zone": false,
        "display_name": "cn-north-7a",
        "i18n": {
          "en_us": "AZ1",
          "zh_cn": "可用区1"
        },
        "product_ids": [],
        "sold_out": {
          "products": []
        },
        "visible": true
      },
      {
        "availability_zone": "cn-north-7b",
        "default_availability_zone": false,
        "display_name": "cn-north-7b",
        "i18n": {
          "en_us": "AZ2",
          "zh_cn": "可用区2"
        },
        "product_ids": [],
        "sold_out": {
          "products": []
        },
        "visible": true
      }
    ],
    "IES": [
      {
        "availability_zone": "cn-north-7c",
        "default_availability_zone": false,
        "display_name": "cn-north-7c",
        "i18n": {
          "en_us": "AZ3",
          "zh_cn": "可用区3"
        },
        "product_ids": [],
        "sold_out": {
          "products": []
        },
        "visible": true
      }
    ]
  },
  "default_type": "CENTER",
  "support_type": [
    "CENTER"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
