# RunSearch

从指定服务实例中进行搜索。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mms/{{service_name}}/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务实例的名称，用户创建服务实例时指定。
  --search_type
    required    string    body    搜索类型，必须为服务实例支持的搜索类型。服务实例的搜索类型列表可在创建服务实例时进行配置。
    > 可以使用枚举名或者枚举值（例如IMAGE/0），枚举值可能会变动，建议使用枚举名。
  --custom_num_tags.{*}.from
    optional    number    body    数值下界，默认包含该下界。
  --custom_num_tags.{*}.to
    optional    number    body    数值上界，默认包含该上界。
  --custom_tags.{*}.[N]
    optional    array<string>    body    自定义字符标签，用于对搜索结果进行条件过滤。格式为键值对{key:value}。
    - key: 必须为服务实例custom_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 标签值列表，列表内多个标签值为“或”关系，即满足一个即可。列表长度范围为[1, 32]，标签值类型为字符串，字符长度范围为[1, 64]。
  --image_base64
    optional    string    body    图像文件的base64字符串，基于图像搜索时，与image_url二选一。要求如下：
    - 格式：目前仅支持JPEG/JPG/PNG/BMP/WEBP格式的图像。
    - 大小：图像文件大小要求不超过5M。
    - 尺寸：默认情况下，要求图像的最短边大于64px，最长边小于4096px。部分服务类型有特殊要求，可参见服务类型说明。
    - 其他：图片中不能包含旋转信息。
  --image_url
    optional    string    body    图像文件的服务可访问URL，字符长度范围为[1, 4096]。基于图像搜索时，与image_base64二选一。
  --keywords.[N]
    optional    array<string>    body    关键词列表，搜索时关键词数量范围为[1, 10]，关键词字符长度范围为[1, 64]。使用KEYWORD搜索类型进行搜索时，必须提供该参数。
  --last_item.id
    optional    string    body    结果的唯一ID。
  --last_item.score
    optional    number    body    结果的得分。
  --limit
    optional    integer    body    返回搜索结果的数量，默认为10，取值范围为[1, 1000]。
  --min_score
    optional    number    body    返回搜索结果的最小得分，用于对搜索结果进行score过滤，取值范围为[0, 1]。
    - 目前仅对IMAGE/CATEGORY搜索类型生效。
  --offset
    optional    integer    body    返回搜索结果的偏移量，即返回序号在[offset, offset+limit]内的搜索结果。默认为0，取值范围为[0, N]。
    - 默认情况下，搜索要求offset+limit <= 1000。
    - 针对支持全量召回的场景，使用全量召回时，要求offset必须为0。
  --optional_params.box
    optional    string    body    目标矩形框坐标，如给定则不进行目标检测，直接使用该box作为目标。格式为“x1,y1,x2,y2”（无空格），x1/y1为目标左上角坐标，x2/y2为目标右下角坐标，具体要求如下：
    - 0 <= x1 < x2 <= width，默认要求x2-x1 >= 15，具体可参考服务类型说明。
    - 0 <= y1 < y2 <= height，默认要求y2-y1 >= 15，具体可参考服务类型说明。
  --optional_params.category
    optional    integer    body    对象类目，如给定则不进行对象分类，直接使用该category作为类目。具体类目信息可参见对应的服务类型说明。
  --optional_params.collapse_key
    optional    string    body    去重标签名，必须为服务实例custom_tags中已存在的key。
    - 如给定则会对该key下相同value的数据进行去重，仅保留得分最高的数据。
    - 针对没有设置该标签的数据，会直接过滤。
  --optional_params.do_cls
    optional    boolean    body    是否进行对象分类，默认为true。
  --optional_params.do_det
    optional    boolean    body    是否进行目标检测，默认为true。
  --optional_params.max_scan_num
    optional    integer    body    扫描节点上限。值越大精度越高，查询速度变慢。默认值为10000。
  --optional_params.nprobe
    optional    integer    body    查询考察中心点的数目。值越大精度越高，查询速度变慢。默认值为100。
  --optional_params.text_lang
    optional    string    body    文本字符串的语言类型枚举值。
  --text
    optional    string    body    文本字符串，字符长度范围为[1, 512]。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunSearch/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunSearch/v2 --skeleton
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
    "image_base64": "value",
    "image_url": "value",
    "keywords": [
      {}
    ],
    "last_item": {
      "id": "value",
      "score": 1
    },
    "limit": 1,
    "min_score": 1,
    "offset": 1,
    "optional_params": {
      "box": "value",
      "category": 1,
      "collapse_key": "value",
      "do_cls": true,
      "do_det": true,
      "max_scan_num": 1,
      "nprobe": 1,
      "text_lang": "value"
    },
    "search_type": "value",
    "text": "value"
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

```bash
hcloud ImageSearch RunSearch/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    搜索完成返回success。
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
  data.search_info.total_num
    integer    搜索结果总数。
  data.search_info.return_num
    integer    返回结果总数。
  data.search_info.search_time
    integer    搜索过程耗时，单位为毫秒。
  data.search_info.last_item.score
    number    结果的得分。
  data.search_info.last_item.id
    string    结果的唯一ID。
  data.image_info.box
    string    用于搜索的主体目标框。
  data.image_info.category
    integer    用于搜索的主体类目序号。
  data.image_info.category_name
    string    用于搜索的主体类目名称。
  data.image_info.objects.[N].box
    string    主体目标框。
  data.image_info.objects.[N].category
    integer    主体类目序号。
  data.image_info.objects.[N].category_name
    string    主体类目名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "image_info": {
      "box": "26,223,771,704",
      "category": 11,
      "category_name": "electronics",
      "objects": [
        {
          "box": "26,223,771,704",
          "category": 11,
          "category_name": "electronics"
        },
        {
          "box": "55,66,420,315",
          "category": 0,
          "category_name": "others"
        }
      ]
    },
    "items": [
      {
        "id": "electronics_01",
        "score": 1,
        "source": {
          "custom_num_tags": {
            "year": 2022
          },
          "custom_tags": {
            "brand": "HUAWEI"
          },
          "desc": "行摄天地，纵横自然，我心宇宙"
        }
      }
    ],
    "search_info": {
      "return_num": 1,
      "search_time": 512,
      "total_num": 10
    }
  },
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMS.0003",
  "error_msg": "Invalid parameter: custom_tags"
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
