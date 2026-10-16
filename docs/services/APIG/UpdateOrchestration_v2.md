# UpdateOrchestration

更新编排规则

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations/{{orchestration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --orchestration_id
    required    string    path    编排规则编号
  --orchestration_name
    required    string    body    编排映射规则名称。
    
    支持英文，数字，下划线，且只能以英文开头，3-64个字符，同一实例下不允许重名。
  --orchestration_strategy
    required    string    body    编排策略，有以下几种策略类型：
    - list：列表；
    - hash：哈希；
    - range：区间；
    - hash_range: 哈希+区间；
    - none_value: 空值映射；
    - default: 默认值映射；
    - head_n: 截取前n项；
    - tail_n: 截取后n项；
    当编排策略为list时，orchestration_map列表长度*map_param_list长度不超过3000。
  --is_preprocessing
    optional    boolean    body    是否为预处理策略，预处理策略只会生成临时参数作为后面参数编排规则的入参标记。当为预处理策略时，该编排规则不能作为除default之外的最后一个编排规则。
  --orchestration_map.[N].intercept_length
    optional    integer    body    截取长度，取值范围为1-100，当策略类型为head_n和tail_n时必填，当截取长度大于参数长度时，截取参数的结果为完整参数。
  --orchestration_map.[N].map_param_list.[N]
    optional    array<string>    body    用于映射编排后参数的列表配置，当orchestration_strategy=list时必填，列表长度范围为0-3000。
    
    列表的取值只支持英文，数字，中划线和下划线，1-128个字符。
  --orchestration_map.[N].map_param_range.range_end
    optional    string    body    区间终止值。
    
    为可以转换成integer的string，转换后的range_end的范围为0-9223372036854775807，
    range_start不大于range_end。
  --orchestration_map.[N].map_param_range.range_start
    optional    string    body    区间起始值。
    
    为可以转换成integer的string，转换后的range_start的范围为0-9223372036854775807，
    range_start不大于range_end。
  --orchestration_map.[N].mapped_param_value
    optional    string    body    编排后的参数取值，只支持英文和数字，1-128个字符。
    当orchestration_strategy为hash、head_n、tail_n，或者is_preprocessing为false时，非必填，其他情况必填。
  --orchestration_mapped_param.mapped_param_location
    optional    string    body    编排后的参数位置，支持query和header。
  --orchestration_mapped_param.mapped_param_name
    optional    string    body    编排后的请求参数名，只支持英文，数字，中划线，必须以英文开头，1-128个字符，不能与已有的参数重名，默认会透传到后端。
  --orchestration_mapped_param.mapped_param_type
    optional    string    body    编排后的参数类型，支持string和number。
```

## 请求示例

1. 执行 `hcloud APIG UpdateOrchestration/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateOrchestration/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_preprocessing": true,
    "orchestration_map": [
      {
        "intercept_length": 1,
        "map_param_list": [
          {}
        ],
        "map_param_range": {
          "range_end": "value",
          "range_start": "value"
        },
        "mapped_param_value": "value"
      }
    ],
    "orchestration_mapped_param": {
      "mapped_param_location": "value",
      "mapped_param_name": "value",
      "mapped_param_type": "value"
    },
    "orchestration_name": "value",
    "orchestration_strategy": "value"
  },
  "path": {
    "instance_id": "value",
    "orchestration_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateOrchestration/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orchestration_name
    string    编排映射规则名称。
    
    支持英文，数字，下划线，且只能以英文开头，3-64个字符，同一实例下不允许重名。
  orchestration_strategy
    string    编排策略，有以下几种策略类型：
    - list：列表；
    - hash：哈希；
    - range：区间；
    - hash_range: 哈希+区间；
    - none_value: 空值映射；
    - default: 默认值映射；
    - head_n: 截取前n项；
    - tail_n: 截取后n项；
    当编排策略为list时，orchestration_map列表长度*map_param_list长度不超过3000。
  orchestration_mapped_param.mapped_param_name
    string    编排后的请求参数名，只支持英文，数字，中划线，必须以英文开头，1-128个字符，不能与已有的参数重名，默认会透传到后端。
  orchestration_mapped_param.mapped_param_type
    string    编排后的参数类型，支持string和number。
  orchestration_mapped_param.mapped_param_location
    string    编排后的参数位置，支持query和header。
  is_preprocessing
    boolean    是否为预处理策略，预处理策略只会生成临时参数作为后面参数编排规则的入参标记。当为预处理策略时，该编排规则不能作为除default之外的最后一个编排规则。
  orchestration_map.[N].map_param_list.[N]
    array<string>    用于映射编排后参数的列表配置，当orchestration_strategy=list时必填，列表长度范围为0-3000。
    
    列表的取值只支持英文，数字，中划线和下划线，1-128个字符。
  orchestration_map.[N].map_param_range.range_start
    string    区间起始值。
    
    为可以转换成integer的string，转换后的range_start的范围为0-9223372036854775807，
    range_start不大于range_end。
  orchestration_map.[N].map_param_range.range_end
    string    区间终止值。
    
    为可以转换成integer的string，转换后的range_end的范围为0-9223372036854775807，
    range_start不大于range_end。
  orchestration_map.[N].mapped_param_value
    string    编排后的参数取值，只支持英文和数字，1-128个字符。
    当orchestration_strategy为hash、head_n、tail_n，或者is_preprocessing为false时，非必填，其他情况必填。
  orchestration_map.[N].intercept_length
    integer    截取长度，取值范围为1-100，当策略类型为head_n和tail_n时必填，当截取长度大于参数长度时，截取参数的结果为完整参数。
  orchestration_id
    string    编排规则编号。
  orchestration_create_time
    string    编排规则创建时间。
  orchestration_update_time
    string    编排规则更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orchestration_create_time": "2023-07-02T12:31:23.353Z",
  "orchestration_id": "yt655e81d9cb4424bf704ef2b0ac7600",
  "orchestration_map": [
    {
      "map_param_range": {
        "range_end": "1000",
        "range_start": "1"
      },
      "mapped_param_value": "1"
    }
  ],
  "orchestration_mapped_param": {
    "mapped_param_location": "header",
    "mapped_param_name": "shared-tag",
    "mapped_param_type": "number"
  },
  "orchestration_name": "orchestration_demo_1",
  "orchestration_strategy": "range",
  "orchestration_update_time": "2023-07-02T13:31:23.353Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:orchestration_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
