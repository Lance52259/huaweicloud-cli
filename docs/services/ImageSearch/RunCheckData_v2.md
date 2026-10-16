# RunCheckData

检查指定服务实例中的对应数据，支持指定ID检查和条件检查。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mms/{{service_name}}/data/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务实例的名称，用户创建服务实例时指定。
  --custom_num_tags.{*}.from
    optional    number    body    数值下界，默认包含该下界。
  --custom_num_tags.{*}.to
    optional    number    body    数值上界，默认包含该上界。
  --custom_tags.{*}.[N]
    optional    array<string>    body    自定义字符标签，用于对服务实例中的数据进行条件查找。格式为键值对{key:value}。
    - key: 必须为服务实例custom_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 标签值列表，列表内多个标签值为“或”关系，即满足一个即可。列表长度范围为[1, 32]，标签值类型为字符串，字符长度范围为[1, 64]。
  --item_id
    optional    string    body    数据的服务实例级唯一标识，字符长度范围为[1, 256]。
    - item_id/custom_tags/custom_num_tags中必须给定至少一个参数，以支持对服务实例中的数据进行指定ID检查或条件检查。
    - 如给定item_id参数，则进行指定ID检查，否则进行条件检查。
  --last_item.id
    optional    string    body    结果的唯一ID。
  --last_item.score
    optional    number    body    结果的得分。
  --limit
    optional    integer    body    返回检查结果的数量，默认为10，取值范围为[1, 100]。仅对条件检查生效。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunCheckData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunCheckData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_num_tags": {
      "{*}": {
        "from": 1,
        "to": 1
      }
    },
    "custom_tags": {
      "{*}": [
        {}
      ]
    },
    "item_id": "value",
    "last_item": {
      "id": "value",
      "score": 1
    },
    "limit": 1
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

```bash
hcloud ImageSearch RunCheckData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    检查数据完成返回success。
  data.existed
    boolean    数据是否存在，存在返回true，不存在返回false。仅在指定ID检查时包含该字段。
  data.item_info.desc
    string    数据描述信息。
  data.item_info.custom_tags.{*}
    string    数据自定义字符标签。
  data.item_info.custom_num_tags.{*}
    number    数据自定义数值标签。
  data.item_info.keywords.[N]
    array<string>    数据关键词列表。
  data.items.[N].id
    string    数据唯一ID。
  data.items.[N].score
    number    数据匹配分数。
  data.items.[N].source.desc
    string    数据描述信息。
  data.items.[N].source.custom_tags.{*}
    string    数据自定义字符标签。
  data.items.[N].source.custom_num_tags.{*}
    number    数据自定义数值标签。
  data.items.[N].source.keywords.[N]
    array<string>    数据关键词列表。
  data.check_info.total_num
    integer    符合条件的结果总数。
  data.check_info.return_num
    integer    返回的结果总数。
  data.check_info.last_item.score
    number    结果的得分。
  data.check_info.last_item.id
    string    结果的唯一ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "existed": true,
    "item_info": {
      "custom_num_tags": {
        "year": 2022
      },
      "custom_tags": {
        "brand": "HUAWEI"
      },
      "desc": "行摄天地，纵横自然，我心宇宙"
    }
  },
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMS.0003",
  "error_msg": "Invalid parameter: item_id"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MMS.0001",
  "error_msg": "Request is unauthorized."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMS.1015",
  "error_msg": "Process INDEX failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
