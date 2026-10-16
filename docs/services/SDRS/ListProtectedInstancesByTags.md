# ListProtectedInstancesByTags

使用标签过滤保护实例

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），count(查询总条数)。如果是filter就按照过滤条件查询，如果是count，只需要返回总条数，禁止返回其他字段。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1。
  --matches.[N].key
    optional    string    body    键。目前限定为resource_name，后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
  --not_tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。key不能为空或者空字符串，不能为空格，使用之前先trim 前后半角空格。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，使用之前先trim 前后半角空格。\*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配。不能只传入“\*”。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。key不能为空或者空字符串，不能为空格，使用之前先trim 前后半角空格。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，使用之前先trim 前后半角空格。\*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配。不能只传入“\*”。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --offset
    optional    string    body    索引位置，偏移量（action为count时无此参数）从第一条数据偏移offset条数据后开始查询，如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。key不能为空或者空字符串，不能为空格，使用之前先trim 前后半角空格。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，使用之前先trim 前后半角空格。\*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配。不能只传入“\*”。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --tags_any.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。key不能为空或者空字符串，不能为空格，使用之前先trim 前后半角空格。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，使用之前先trim 前后半角空格。\*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配。不能只传入“\*”。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud SDRS ListProtectedInstancesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListProtectedInstancesByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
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
    "project_id": "value"
  }
}
```

```bash
hcloud SDRS ListProtectedInstancesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    保护实例ID。
  resources.[N].resource_detail.id
    string    保护实例的ID。
  resources.[N].resource_detail.name
    string    保护实例的名称。
  resources.[N].resource_detail.description
    string    保护实例的描述。
  resources.[N].resource_detail.status
    string    保护实例的状态。
  resources.[N].resource_detail.source_server
    string    生产站点云服务器ID。
  resources.[N].resource_detail.target_server
    string    容灾站点云服务器ID。
  resources.[N].resource_detail.server_group_id
    string    保护组的ID。
  resources.[N].resource_detail.created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  resources.[N].resource_detail.updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  resources.[N].resource_detail.metadata.__system__frozen
    string    保护实例元数据中资源冻结的字段。
    true：表示资源被冻结。
    空：表示资源没有被冻结。
  resources.[N].resource_detail.attachment.[N].replication
    string    复制对ID。
  resources.[N].resource_detail.attachment.[N].device
    string    挂载点。
  resources.[N].resource_detail.tags.[N].key
    string    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  resources.[N].resource_detail.tags.[N].value
    string    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  resources.[N].resource_detail.progress
    integer    保护实例的同步进度。单位：百分比（%）。
  resources.[N].resource_detail.priority_station
    string    标识保护实例所在保护组的当前生产站点可用区。source：表示当前生产站点可用区为保护组source_availability_zone的值。target：表示当前生产站点可用区为保护组的target_availability_zone的值。
  resources.[N].tags.[N].key
    string    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  resources.[N].tags.[N].value
    string    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  resources.[N].resource_name
    string    保护实例名称，没有名称时默认为空字符串。
  total_count
    integer    总记录数。该值不受过滤条件的影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "attachment": [
          {
            "device": "/dev/vda",
            "replication": "42e2016e-b96e-4f75-aa57-1377a9cb45e4"
          }
        ],
        "created_at": "2019-05-28 08:17:50.066",
        "description": null,
        "id": "d5a00c87-6b82-414a-a09e-59c37fff44d0",
        "metadata": {},
        "name": "Protected-Instance-c801",
        "priority_station": "source",
        "progress": 100,
        "server_group_id": "525fbd01-d4d1-44fc-b341-6d734bcce245",
        "source_server": "73aff1d7-48d2-494e-a9f1-a7d3ffad31ff",
        "status": "protected",
        "tags": [
          {
            "key": "GH1111113fffffKdddddd",
            "value": "aaappppppppddddddd"
          }
        ],
        "target_server": "0f6bc56b-a3bb-4707-a4fb-ccd4db5fac59",
        "updated_at": "2019-05-30 01:40:00.74"
      },
      "resource_id": "d5a00c87-6b82-414a-a09e-59c37fff44d0",
      "resource_name": "Protected-Instance-c801",
      "tags": [
        {
          "key": "GH1111113fffffKdddddd",
          "value": "aaappppppppddddddd"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
