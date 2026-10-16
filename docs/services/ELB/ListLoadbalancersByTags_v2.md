# ListLoadbalancersByTags

根据标签过滤查询负载均衡实例。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/loadbalancers/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识（仅限于filter，count）： filter（过滤），如果是filter就是分页查询 count(查询总条数)，按照条件将总条数返回。
  --limit
    optional    integer    body    分页大小。
  --matches.[N].key
    optional    string    body    键。目前只支持resource_name。表示匹配资源实例的名称。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符 。当key为resource_name时，表示待匹配的资源实例的名称。
  --offset
    optional    integer    body    分页起始。
  --tags.[N].key
    optional    string    body    标签的键。最大长度127个unicode字符。
  --tags.[N].values.[N]
    optional    array<string>    body    标签的值列表。每个值最大长度255个unicode字符， value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud ELB ListLoadbalancersByTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListLoadbalancersByTags/v2 --skeleton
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
    "offset": 1,
    "tags": [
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
hcloud ELB ListLoadbalancersByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。当resources为空时，表示名称为matches字段中指定的value的负载均衡器个数；resources不为空时，表示和tags字段匹配的负载均衡器的个数。
  resources.[N].resource_id
    string    资源ID.
  resources.[N].resource_name
    string    资源名称。
  resources.[N].resource_detail
    string    资源描述。
  resources.[N].tags.[N].key
    string    键。最大长度36个unicode字符。 key不能为空。
    搜索时不对此参数做校验
    不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
  resources.[N].tags.[N].value
    string    值列表。每个值最大长度255个unicode字符，如果values为空列表，则表示any_value。value之间为或的关系。不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
  resources.[N].super_resource_id
    string    父级资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": "my lb",
      "resource_id": "01922d0b-23f1-42e0-b081-fdf75a607e87",
      "resource_name": "elb_localtest1",
      "tags": [
        {
          "key": "tag11",
          "value": "v11"
        },
        {
          "key": "tag1",
          "value": "v1"
        },
        {
          "key": "tag22",
          "value": "v22"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
