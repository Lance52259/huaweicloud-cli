# ListTagResourceInstances

通过标签查询资源实例

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/{{resource_type}}/resource-instances/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    - 专线服务资源类型，包括dc-directconnect/dc-vgw/dc-vif
    - dc-directconnect: 专线物理连接
    - dc-vgw： 虚拟网关
    - dc-vif： 虚拟接口
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），count(查询总条数)
    如果是filter就是分页查询，如果是count只需按照条件将总条数返回即可。禁止返回其他字段。
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1
  --matches.[N].key
    optional    string    body    键。取值范围为包括dc-directconnect/dc-vgw/dc-vif
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
  --not_tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
  --not_tags_any.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
  --offset
    optional    string    body    索引位置， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数（action为count时无此参数）如果action为filter默认为0,必须为数字，不能为负数
  --sys_tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
  --tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
  --tags_any.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListTagResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListTagResourceInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "filter",
    "limit": "string",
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
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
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
hcloud DC ListTagResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_detail
    object    资源详情。
    资源对象，用于扩展。默认为空。
  resources.[N].resource_id
    string    资源的ID。
  resources.[N].resource_name
    string    资源名称，资源没有名称时默认为空字符串。
  resources.[N].tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  resources.[N].tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  resources.[N].sys_tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  resources.[N].sys_tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  total_count
    integer    总记录数。
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535",
  "resources": [],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
