# ListResourceInstances

使用标签过滤查询租户下资源的实例。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型，值为：endpoint_service或endpoint。
    - endpoint_service：云服务器，适用于作为服务器使用。
    - endpoint：虚拟IP，适用于作为虚IP场景使用
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），
    count(查询总条数)如果是filter就按照过滤条件查询，
    如果是count，只需要返回总条数，禁止返回其他字段。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，
    limit最多为1000，不能为负数，最小值为1。
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name，后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。不校验字符集范。
  --not_tags.[N].key
    optional    string    body    键。
    最大长度128个unicode字符。key不能为空。(搜索时不对此参数做字符集校)，
    key不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    每个值最大长度255个unicode字符，校验和使用之前先trim前后半角空格。
    value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。
    value之间为或的关系。(搜索时不对此参数做字符集校验，只做长度校验)。
  --not_tags_any.[N].key
    optional    string    body    键。
    最大长度128个unicode字符。key不能为空。(搜索时不对此参数做字符集校)，
    key不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    每个值最大长度255个unicode字符，校验和使用之前先trim前后半角空格。
    value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。
    value之间为或的关系。(搜索时不对此参数做字符集校验，只做长度校验)。
  --offset
    optional    string    body    索引位置，偏移量（action为count时无此参数）从第一条数据偏移offset条数据后开始查询，
    如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询），
    必须为数字，不能为负数。
  --sys_tags.[N].key
    optional    string    body    键。
    最大长度128个unicode字符。key不能为空。(搜索时不对此参数做字符集校)，
    key不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    每个值最大长度255个unicode字符，校验和使用之前先trim前后半角空格。
    value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。
    value之间为或的关系。(搜索时不对此参数做字符集校验，只做长度校验)。
  --tags.[N].key
    optional    string    body    键。
    最大长度128个unicode字符。key不能为空。(搜索时不对此参数做字符集校)，
    key不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    每个值最大长度255个unicode字符，校验和使用之前先trim前后半角空格。
    value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。
    value之间为或的关系。(搜索时不对此参数做字符集校验，只做长度校验)。
  --tags_any.[N].key
    optional    string    body    键。
    最大长度128个unicode字符。key不能为空。(搜索时不对此参数做字符集校)，
    key不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    每个值最大长度255个unicode字符，校验和使用之前先trim前后半角空格。
    value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。
    value之间为或的关系。(搜索时不对此参数做字符集校验，只做长度校验)。
  --without_any_tag
    optional    boolean    body    默认为false，取值【true/false】,当withoutAnyTag=true， 忽略tags、tagsAny、notTags、notTagsAny参数校验。
```

## 请求示例

1. 执行 `hcloud VPCEP ListResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListResourceInstances --skeleton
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
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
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
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud VPCEP ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID，Endpoint Service ID或Endpoint ID。
  resources.[N].tags.[N].key
    string    键。
    key不能为空，长度1~128个字符（中文也可以输入128个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @。
    _sys_开头属于系统标签，租户不能输入。
    key两头不能有空格字符。
  resources.[N].tags.[N].value
    string    值。
    长度0~255个字符（中文也可以输入255个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @。
    资源标签值可以为空字符串。
  resources.[N].resource_name
    string    资源名称，资源没有名称时，返回ID。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"– action为filter时响应体\n{\n\"resources\": [\n{\n\"resource_id\": \"cdfs_cefs_wesas_12_dsad\",\n\"resource_name\": \"resource1\",\n\"tags\": [\n{\n\"key\": \"key1\", \"value\": \"value1\"\n},\n{\n\"key\": \"key2\", \"value\": \"value1\"\n}\n]\n}\n],\n\"total_count\": 1000\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
