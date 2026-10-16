# ListResourceByTags

使用标签过滤实例

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --resource_type
    required    string    path    资源类型
    - ief-edge_node
    - ief-deployment
    - ief-application
    - ief-device
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），count(查询总条数)
    如果是filter就按照过滤条件查询，如果是count，只需要返回总条数，禁止返回其他字段。
  --console
    optional    boolean    body    确认是否请求源是否为console，通过该字段来判断是否返回resource_detail内容，如果为true则返回，如果为false或者不带该参数则返回空列表。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1
  --matches.[N].key
    optional    string    body    键。限定为resource_name,后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度64个unicode字符。不校验字符集范围。
  --not_tags.[N].key
    optional    string    body    标签key值，长度取值范围为1~36， 仅允许大小写英文字母、数字、下划线、中划线
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签value值，长度取值范围为0~43， 仅允许大小写英文字母、数字、下划线、中划线
  --not_tags_any.[N].key
    optional    string    body    标签key值，长度取值范围为1~36， 仅允许大小写英文字母、数字、下划线、中划线
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签value值，长度取值范围为0~43， 仅允许大小写英文字母、数字、下划线、中划线
  --offset
    optional    string    body    索引位置，偏移量（action为count时无此参数）从第一条数据偏移offset条数据后开始查询，如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数
  --sorted.key
    optional    string    body    按key值对请求内容进行排序
  --sorted.reverse
    optional    boolean    body    是否采用倒序
  --tags.[N].key
    optional    string    body    标签key值，长度取值范围为1~36， 仅允许大小写英文字母、数字、下划线、中划线
  --tags.[N].values.[N]
    optional    array<string>    body    标签value值，长度取值范围为0~43， 仅允许大小写英文字母、数字、下划线、中划线
  --tags_any.[N].key
    optional    string    body    标签key值，长度取值范围为1~36， 仅允许大小写英文字母、数字、下划线、中划线
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签value值，长度取值范围为0~43， 仅允许大小写英文字母、数字、下划线、中划线
```

## 请求示例

1. 执行 `hcloud IEF ListResourceByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListResourceByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "console": true,
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "offset": "value",
    "sorted": {
      "key": "value",
      "reverse": true
    },
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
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

```bash
hcloud IEF ListResourceByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].tags.[N].key
    string    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  resources.[N].tags.[N].value
    string    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  resources.[N].resource_name
    string    资源名称，资源没有名称时默认为空字符串。
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "e25307d4-bd25-4c29-ba7f-176376ed2f99",
      "resource_name": "node_test_0108_1",
      "tags": [
        {
          "key": "testtest",
          "value": ""
        },
        {
          "key": "test",
          "value": "value2"
        }
      ]
    },
    {
      "resource_id": "fc3aeee8-24e1-4912-bf7a-54854251d0e5",
      "resource_name": "node_test-0109_1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "test",
          "value": ""
        }
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
