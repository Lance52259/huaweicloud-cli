# ListNatGatewayByTag

- 使用标签过滤公网NAT网关资源实例。
- 标签管理服务需要提供按标签过滤公网NAT网关服务实例并汇总显示在列表中，需要公网NAT网关服务提供查询能力。
- 资源默认按照创建时间倒序，资源tag也按照创建时间倒序。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/nat_gateways/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    - 操作标识（仅限于filter，count）：filter（过滤），count（查询总条数）
    - 如果是filter就是分页查询，如果是count只需按照条件将总条数返回即可。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1
  --matches.[N].key
    optional    string    body    键。限定为resource_name。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
  --not_tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。(搜索时不对此参数做校验) ，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后空格。
  --not_tags.[N].values.[N]
    optional    array<string>    body    - 值列表。每个值最大长度255个unicode字符，不能为空格，校验和使用之前先trim 前后空格。
    - *为系统保留字符，value可为空但不可缺省。
    - 如果里面的value是以\*开头表示按照\*后面的值全模糊匹配。
    - 如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。(搜索时不对此参数做校验) ，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后空格。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    - 值列表。每个值最大长度255个unicode字符，不能为空格，校验和使用之前先trim 前后空格。
    - *为系统保留字符，value可为空但不可缺省。
    - 如果里面的value是以\*开头表示按照\*后面的值全模糊匹配。
    - 如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --offset
    optional    string    body    （索引位置），
    从offset指定的下一条数据开始查询。查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数（action为count时无此参数）如果action为filter默认为0，必须为数字，不能为负数
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。(搜索时不对此参数做校验) ，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后空格。
  --tags.[N].values.[N]
    optional    array<string>    body    - 值列表。每个值最大长度255个unicode字符，不能为空格，校验和使用之前先trim 前后空格。
    - *为系统保留字符，value可为空但不可缺省。
    - 如果里面的value是以\*开头表示按照\*后面的值全模糊匹配。
    - 如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。(搜索时不对此参数做校验) ，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后空格。
  --tags_any.[N].values.[N]
    optional    array<string>    body    - 值列表。每个值最大长度255个unicode字符，不能为空格，校验和使用之前先trim 前后空格。
    - *为系统保留字符，value可为空但不可缺省。
    - 如果里面的value是以\*开头表示按照\*后面的值全模糊匹配。
    - 如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud NAT ListNatGatewayByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListNatGatewayByTag --skeleton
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
hcloud NAT ListNatGatewayByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail
    object    资源详情。资源对象，用于扩展。默认为空
  resources.[N].tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。不能包含非打印字符ASCII(0-31)，*,<,>,\\,=
  resources.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符，可以为空字符串。不能包含非打印字符ASCII(0-31), *,<,>,\\,=
  resources.[N].resource_name
    string    资源名称，没有默认为空字符串
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "e5ad289f-9c56-4daf-b08b-2e53a983473a",
      "resource_name": "nat_gateways",
      "tags": [
        {
          "key": "key2",
          "value": "value4"
        },
        {
          "key": "key2",
          "value": "value3"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
