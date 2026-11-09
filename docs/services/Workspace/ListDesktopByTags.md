# ListDesktopByTags

使用标签过滤桌面。该接口已废弃，请使用post /v2/{project_id}/desktops/resource-instances/action

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/resource_instances/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    如果是filter就是分页查询，如果是count只需按照条件将总条数返回即可。
  --limit
    optional    string    body    默认为1000。
  --matches.[N].key
    optional    string    body    搜索时要匹配的字段。
  --matches.[N].value
    optional    string    body    搜索时匹配的值，当key=resource_name时为模糊匹配。
  --not_tags.[N].key
    optional    string    body    标签key。
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签value。
  --not_tags_any.[N].key
    optional    string    body    标签key。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签value。
  --offset
    optional    string    body    默认为0。
  --tags.[N].key
    optional    string    body    标签key。
  --tags.[N].values.[N]
    optional    array<string>    body    标签value。
  --tags_any.[N].key
    optional    string    body    标签key。
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签value。
  --without_any_tag
    optional    boolean    body    包含任意一个标签,该字段为true时查询所有不带标签的资源。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListDesktopByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopByTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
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
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListDesktopByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    指定查询信息列表的偏移量，默认为0。
  resources.[N].resource_detail
    string    计算机信息。
  resources.[N].resource_id
    string    计算机id。
  resources.[N].resource_name
    string    计算机名称。
  resources.[N].tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  resources.[N].tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  total_count
    integer    数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offset": 0,
  "resources": [
    {
      "resource_id": "4dcadc5a-c2e6-458f-913e-df2aa7e93a97",
      "resource_name": "TEST",
      "tags": [
        {
          "key": "env_type",
          "value": "PerfTest"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
