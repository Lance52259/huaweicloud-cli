# ListClustersByTags

使用标签过滤集群。

集群默认按照创建时间倒序，集群tag也按照创建时间倒序。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），count(查询总条数)。
    
    如果是filter则为分页查询，如果是count会按照条件将总条数返回。
  --limit
    optional    integer    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1。
  --matches.[N].key
    optional    string    body    键。当前只有resource_name可用，表示集群的名称，后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度64个unicode字符。
  --not_tags.[N].key
    optional    string    body    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --not_tags_any.[N].key
    optional    string    body    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --offset
    optional    integer    body    （索引位置），从offset指定的下一条数据开始查询。查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数（action为count时无此参数）如果action为filter默认为0,必须为数字，不能为负数。
  --tags.[N].key
    optional    string    body    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --tags.[N].values.[N]
    optional    array<string>    body    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --tags_any.[N].key
    optional    string    body    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
```

## 请求示例

1. 执行 `hcloud MRS ListClustersByTags/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ListClustersByTags/v1 --skeleton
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
hcloud MRS ListClustersByTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail
    string    资源详情
  resources.[N].tags.[N].key
    string    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  resources.[N].tags.[N].value
    string    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  resources.[N].resource_name
    string    资源名称
  total_count
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "clusterA",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": "1000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
