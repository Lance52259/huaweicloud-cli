# ListAzs

该接口用于查询云桌面支持的可用分区列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/availability-zones/summary`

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
hcloud Workspace ListAzs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  support_type.[N]
    array<string>    支持类型。
  default_type
    string    默认类型。
  azs.{*}.[N].availability_zone
    string    可用区名称。
  azs.{*}.[N].i18n.zh_cn
    string    可用分区中文名称。
  azs.{*}.[N].i18n.en_us
    string    可用分区英语名称。
  azs.{*}.[N].i18n.es_us
    string    可用分区西班牙语名称。
  azs.{*}.[N].i18n.pt_br
    string    可用分区葡萄牙语名称。
  azs.{*}.[N].default_availability_zone
    boolean    是否为默认可用分区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "azs": {
    "CENTER": [
      {
        "availability_zone": "string",
        "default_availability_zone": true,
        "i18n": {
          "en_us": "string",
          "zh_cn": "string"
        }
      }
    ],
    "IES": [
      {
        "availability_zone": "string",
        "default_availability_zone": true,
        "i18n": {
          "en_us": "string",
          "zh_cn": "string"
        }
      }
    ]
  },
  "default_type": "string",
  "support_type": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
