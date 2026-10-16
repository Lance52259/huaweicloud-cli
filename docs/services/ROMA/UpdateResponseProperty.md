# UpdateResponseProperty

修改响应属性

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/link/instances/{{instance_id}}/services/{{service_id}}/commands/{{command_id}}/responses/{{property_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command_id
    required    integer    path    命令ID
  --instance_id
    required    string    path    实例ID
  --property_id
    required    integer    path    属性/请求属性/响应属性ID
  --service_id
    required    string    path    服务ID
  --data_type
    required    string    body    属性数据类型，枚举值大小写敏感；number格式为数字，范围±1.0 x 10^-28 to ±7.9228 x 10^28；sting为字符串；integer为整数；datetime为时间，格式为yyyyMMddTHHmmss；json为自定义json格式
  --property_name
    required    string    body    属性名称，首位必须为字母，支持大小写字母，数字，中划线及下划线，长度2-50
  --required
    required    integer    body    是否必填 0-非必填 1-必填
  --description
    optional    string    body    属性描述，长度0-200
  --enum_dict
    optional    object    body    当数据类型为boolean枚举值时填写json格式数据，形如"enum_dict":{"0":"xxx","1":"xxx"}
  --enum_list
    optional    string    body    string的枚举值数组，使用逗号分隔
  --max
    optional    string    body    最大值，当data_type为integer或number时必填
  --max_length
    optional    integer    body    字符串最大长度，当data_type为string, datetime, json时必填,自动向下取整
  --min
    optional    string    body    最小值，当data_type为integer或number时必填
  --step
    optional    string    body    步长，当data_type为integer或number时必填
  --unit
    optional    string    body    属性单位
```

## 请求示例

1. 执行 `hcloud ROMA UpdateResponseProperty --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateResponseProperty --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_type": "value",
    "description": "value",
    "enum_dict": "value",
    "enum_list": "value",
    "max": "value",
    "max_length": 1,
    "min": "value",
    "property_name": "value",
    "required": 1,
    "step": "value",
    "unit": "value"
  },
  "path": {
    "command_id": 1,
    "instance_id": "value",
    "project_id": "value",
    "property_id": 1,
    "service_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateResponseProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  property_id
    integer    属性ID
  property_name
    string    属性名称，首位必须为字母，支持大小写字母，数字，中划线及下划线，长度2-50
  description
    string    属性描述，长度0-200
  data_type
    string    属性数据类型，boolean枚举值大小写敏感；number格式为数字，范围±1.0 x 10^-28 to ±7.9228 x 10^28；string为字符串；integer为整数；datetime为时间，格式为yyyyMMddTHHmmss；json为自定义json格式; array为数组类型
  required
    integer    是否必填 0-非必填 1-必填
  min
    string    最小值，当data_type为integer或number时有效
  max
    string    最大值，当data_type为integer或number时有效
  step
    string    步长，当data_type为integer或number时有效
  max_length
    integer    字符串最大长度，当data_type为string, datetime, json时有效
  unit
    string    属性单位
  enum_list
    string    string的枚举值数组，使用逗号分隔
  enum_dict
    object    当数据类型为boolean枚举值时填写json格式数据，形如"enum_dict":{"0":"xxx","1":"xxx"}
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_type": "datetime",
  "description": null,
  "enum_list": null,
  "max": 65536,
  "max_length": "10",
  "min": 0,
  "property_id": 3320,
  "property_name": "p2",
  "required": 0,
  "step": 1,
  "unit": "yuan"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
