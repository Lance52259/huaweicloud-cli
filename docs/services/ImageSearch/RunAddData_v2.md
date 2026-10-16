# RunAddData

添加数据到指定服务实例中。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mms/{{service_name}}/data/add`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务实例的名称，用户创建服务实例时指定。
  --item_id
    required    string    body    数据的服务实例级唯一标识，字符长度范围为[1, 256]。
  --custom_num_tags.{*}
    optional    number    body    数据的自定义数值标签，用于进行条件过滤。格式为键值对{key:value}。
    - key: 必须为服务实例custom_num_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 类型为数值，格式为double。
  --custom_tags.{*}
    optional    string    body    数据的自定义字符标签，用于进行条件过滤。格式为键值对{key:value}。
    - key: 必须为服务实例custom_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 类型为字符串，字符长度范围为[1, 64]。
  --desc
    optional    string    body    数据的描述信息，字符长度范围为[1, 2048]。
  --force
    optional    boolean    body    是否强制添加数据，默认为false。
    - false: 数据已存在则不进行添加。
    - true: 数据已存在仍然覆盖添加。
  --image_base64
    optional    string    body    图像文件的base64字符串，图像入库时，与image_url二选一。要求如下：
    - 格式：目前仅支持JPEG/JPG/PNG/BMP/WEBP格式的图像。
    - 大小：图像文件大小要求不超过5M。
    - 尺寸：默认情况下，要求图像的最短边大于64px，最长边小于4096px。部分服务类型有特殊要求，可参见服务类型说明。
    - 其他：图片中不能包含旋转信息。
  --image_url
    optional    string    body    图像文件的服务可访问URL，字符长度范围为[1, 4096]。图像入库时，与image_base64二选一。
  --keywords.[N]
    optional    array<string>    body    关键词列表，关键词数量范围为[1, 100]，关键词字符长度范围为[1, 64]。支持关键词搜索的服务实例添加数据时，如给定此参数，则直接使用给定的keywords作为关键词，否则会自动生成对应的keywords。
  --optional_params.box
    optional    string    body    目标矩形框坐标，如给定则不进行目标检测，直接使用该box作为目标。格式为“x1,y1,x2,y2”（无空格），x1/y1为目标左上角坐标，x2/y2为目标右下角坐标，具体要求如下：
    - 0 <= x1 < x2 <= width，默认要求x2-x1 >= 15，具体可参考服务类型说明。
    - 0 <= y1 < y2 <= height，默认要求y2-y1 >= 15，具体可参考服务类型说明。
  --optional_params.category
    optional    integer    body    对象类目，如给定则不进行对象分类，直接使用该category作为类目。具体类目信息可参见对应的服务类型说明。
  --optional_params.do_cls
    optional    boolean    body    是否进行对象分类，默认为true。
  --optional_params.do_det
    optional    boolean    body    是否进行目标检测，默认为true。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunAddData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunAddData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_num_tags": {
      "{*}": 1
    },
    "custom_tags": {
      "{*}": "value"
    },
    "desc": "value",
    "force": true,
    "image_base64": "value",
    "image_url": "value",
    "item_id": "value",
    "keywords": [
      {}
    ],
    "optional_params": {
      "box": "value",
      "category": 1,
      "do_cls": true,
      "do_det": true
    }
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

```bash
hcloud ImageSearch RunAddData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    添加数据完成返回success。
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
      "objects": [
        {
          "box": "26,223,771,704",
          "category": 11,
          "category_name": "electronics"
        }
      ]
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
