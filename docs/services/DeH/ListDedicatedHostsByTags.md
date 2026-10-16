# ListDedicatedHostsByTags

使用标签过滤专属主机列表，并返回专属主机使用的所有标签。

标签管理服务（TMS）使用该接口过滤专属主机列表。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/dedicated-host-tags/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识，包括filter和count两种。
    1.filter：表示按标签过滤专属主机，返回符合条件的专属主机列表。此时，为分页查询。
    2.count：表示按标签搜索专属主机，返回符合条件的专属主机个数。
  --limit
    optional    integer    body    查询返回的专属主机数量限制，最多为1000，不能为负数。
    1.如果action的值为count，此参数无效。
    2.如果action的值为filter，limit默认为1000。
  --matches.[N].key
    optional    string    body    键，表示要匹配的字段。
    
    key不能重复，value为匹配的值。
    
    此字段为固定字典值。
    
    不允许为空字符串。
    
    当前key的参数值仅支持resource_name，此时value的参数值为专属主机名称。
  --matches.[N].value
    optional    string    body    值。
    
    每个值最大长度为255个unicode字符。
    
    不可以为空 。
  --not_tags.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    key不能为空。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    最多10个value。
    
    value不允许重复。
    
    每个值最大长度255个unicode字符。
    
    如果value缺失则表示any_value。
    
    value之间为“或”的关系。
  --not_tags_any.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    key不能为空。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    最多10个value。
    
    value不允许重复。
    
    每个值最大长度255个unicode字符。
    
    如果value缺失则表示any_value。
    
    value之间为“或”的关系。
  --offset
    optional    integer    body    索引位置，从offset指定的下一条数据开始查询。必须为数字，不能为负数。
    查询第一页数据时，不需要传入此参数。查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。
    1.如果action的值为count，此参数无效。
    2.如果action的值为filter，offset默认为0。
  --tags.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    最多10个value。
    
    value不允许重复。
    
    每个值最大长度255个unicode字符。
    
    如果value缺失则表示any_value。
    
    value之间为“或”的关系。
  --tags_any.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    key不能为空。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    最多10个value。
    
    value不允许重复。
    
    每个值最大长度255个unicode字符。
    
    如果value缺失则表示any_value。
    
    value之间为“或”的关系。
```

## 请求示例

1. 执行 `hcloud DeH ListDedicatedHostsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH ListDedicatedHostsByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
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
    "offset": 1,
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
hcloud DeH ListDedicatedHostsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    专属主机ID。
  resources.[N].resource_detail
    string    专属主机详情。
    
    该字段用于后续扩展，默认为空。
  resources.[N].tags.[N].key
    string    键。
    长度不超过36个Unicode字符。
    不能为空。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
  resources.[N].tags.[N].value
    string    值。
    长度不超过43个Unicode字符。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
  resources.[N].resource_name
    string    资源名称。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
