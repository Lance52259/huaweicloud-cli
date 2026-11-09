# ListResourceInstances

根据项目ID查询指定资源类型的资源实例。资源、资源tag默认按照创建时间倒序。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST /autoscaling-api/v1/{{project_id}}/{{resource_type}}/resource_instances/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型，枚举类：SCALING_GROUP_TAG、SCALING_CONFIGURATION_TAG。
  --action
    required    string    body    操作标识（仅限filter，count）：filter（过滤）：即分页查询。count（查询总条数）：按照条件将总条数返回即可。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000，不能为负数，最小值为1。
  --marker
    optional    string    body    分页位置标识（资源ID或索引位置）。
  --matches.[N].key
    optional    string    body    键。暂限定为resource_name。
  --matches.[N].value
    optional    string    body    值。为固定字典值。每个值最大长度255个unicode字符。若为空字符串、resource_id时为精确匹配。
  --not_tags.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --not_tags.[N].values.[N]
    optional    array<string>    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系
  --not_tags_any.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系
  --offset
    optional    string    body    （索引位置），从offset指定的下一条数据开始查询。查询第一页数据时，不需要传入此参数。查询后续页码数据时，将查询前一页数据时，不需要传入此参数。查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。必须为数字，不能为负数。action：count时，无此参数。action：filter时，默认为0
  --tags.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --tags.[N].values.[N]
    optional    array<string>    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系
  --tags_any.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --tags_any.[N].values.[N]
    optional    array<string>    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS ListResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListResourceInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "filter",
    "limit": "100",
    "marker": "string",
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "offset": "string",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源详情ID。
  resources.[N].resource_detail
    string    资源详情。
  resources.[N].tags.[N].key
    string    资源标签值。最大长度36个unicode字符。
  resources.[N].tags.[N].value
    string    资源标签值。
  resources.[N].resource_name
    string    资源名称，没有默认为空字符串。
  total_count
    integer    总记录数。
  marker
    string    分页位置标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "marker": "2",
  "resources": [
    {
      "resource_detail": "SCALING_GROUP_TAG",
      "resource_id": "64af4b6f-ec51-4436-8004-7a8f30080c87",
      "resource_name": "as_scaling_group_1",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    },
    {
      "resource_detail": "SCALING_GROUP_TAG",
      "resource_id": "7122ef51-604b-40e7-b9b2-1de4cd78dc60",
      "resource_name": "as_scaling_group_2",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
