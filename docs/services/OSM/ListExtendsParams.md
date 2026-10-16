# ListExtendsParams

提单时，根据不同的产品或者问题类型，会存在不同的一些附加参数填写

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/config/extends-map`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --business_type_id
    required    string    query    业务类型id
  --incident_sub_type_id
    optional    string    query    工单子类型id
  --product_category_id
    optional    string    query    产品类型id
```

## 请求示例

1. 执行 `hcloud OSM ListExtendsParams --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListExtendsParams --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "business_type_id": "value",
    "incident_sub_type_id": "value",
    "product_category_id": "value"
  }
}
```

```bash
hcloud OSM ListExtendsParams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  extends_params.[N].tips
    string    提示
  extends_params.[N].required
    integer    是否必填
  extends_params.[N].length
    integer    限制长度
  extends_params.[N].language
    string    语言
  extends_params.[N].param_key
    string    参数标识
  extends_params.[N].param_name
    string    参数名称
  extends_params.[N].param_type
    integer    参数类型
  extends_params.[N].param_desc
    string    参数描述
  extends_params.[N].default_value
    string    默认值
  extends_params.[N].max_value
    integer    最大值
  extends_params.[N].min_value
    integer    最小值
  extends_params.[N].select_item
    string    选项值
  extends_params.[N].is_show
    integer    是否展示
  extends_params.[N].is_sensitive
    integer    是否敏感
  common_params.[N].param_key
    string    参数标识
  common_params.[N].param_name
    string    参数名称
  common_params.[N].is_show
    integer    是否展示
  common_params.[N].is_required
    integer    是否必填
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "common_params": {
    "is_required": 1,
    "is_show": 1,
    "param_key": "ecs_instance_id",
    "param_name": "弹性云主机实例id"
  },
  "extends_params": {
    "default_value": null,
    "is_sensitive": 1,
    "is_show": 1,
    "language": "zh-cn",
    "length": 32,
    "max_value": null,
    "min_value": null,
    "param_desc": "弹性云主机实例id",
    "param_key": "ecs_instance_id",
    "param_name": "弹性云主机实例id",
    "param_type": 0,
    "required": 1,
    "select_item": null,
    "tips": "请填写"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
