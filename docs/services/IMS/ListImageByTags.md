# ListImageByTags

该接口用于按标签或其他条件对镜像进行过滤或者计数使用。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/images/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识（区分大小写），支持filter、count。filter就是分页查询；count是只需按照条件将总条数返回即可。
  --limit
    optional    string    body    最大查询记录数(action为count，时此参数无效）如果action为filter默认为10，limit最多为1000，不能为负数，最小值为1。
  --matches.[N].key
    optional    string    body    标签的键
  --matches.[N].value
    optional    string    body    标签的值
  --not_tags.[N].key
    optional    string    body    标签的键。最大长度127个unicode字符，key不能为空。
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签的值列表。每个值最大长度255个unicode字符，如果values为空列表，则标签的值可以是任意值。值列表中的值之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    标签的键。最大长度127个unicode字符，key不能为空。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签的值列表。每个值最大长度255个unicode字符，如果values为空列表，则标签的值可以是任意值。值列表中的值之间为或的关系。
  --offset
    optional    string    body    索引位置， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数（action为count时，此参数无效），如果action为filter默认为0，不能为负数。
  --tags.[N].key
    optional    string    body    标签的键。最大长度127个unicode字符，key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    标签的值列表。每个值最大长度255个unicode字符，如果values为空列表，则标签的值可以是任意值。值列表中的值之间为或的关系。
  --tags_any.[N].key
    optional    string    body    标签的键。最大长度127个unicode字符，key不能为空。
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签的值列表。每个值最大长度255个unicode字符，如果values为空列表，则标签的值可以是任意值。值列表中的值之间为或的关系。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略tag、not_tags、tags_any、not_tags_any字段。
```

## 请求示例

1. 执行 `hcloud IMS ListImageByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ListImageByTags --skeleton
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
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IMS ListImageByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    镜像ID
  resources.[N].resource_detail.status
    string    镜像状态
  resources.[N].tags.[N].key
    string    标签的键
  resources.[N].tags.[N].value
    string    标签的值
  resources.[N].resource_name
    string    镜像名称
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 36
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
