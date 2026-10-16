# ListTagFabricWorkspaces

查询资源实例列表

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/fabric-workspace/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name，后续扩展。
  --matches.[N].value
    optional    string    body    资源标签的值。
  --sys_tags.[N].key
    optional    string    body    键，固定值。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    系统标签的值列表。
  --tags.[N].key
    optional    string    body    资源标签的键。
  --tags.[N].values.[N]
    optional    array<string>    body    资源标签的值列表。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段
```

## 请求示例

1. 执行 `hcloud DataArtsFabric ListTagFabricWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListTagFabricWorkspaces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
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
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsFabric ListTagFabricWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources
    array    资源列表。
  resources.resource_detail
    object    资源详情。 资源对象，用于扩展。默认为空。
  resources.resource_id
    string    workspace的ID
  resources.resource_name
    string    workspace名称
  resources.sys_tags
    array    -
  resources.sys_tags.key
    string    键，固定值。
  resources.sys_tags.value
    string    企业项目ID。
  resources.tags
    array    标签列表，没有标签默认为空数组。
  resources.tags.key
    string    键
  resources.tags.value
    string    值
  total_count
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "01049549-82cd-4b2b-9733-ddb94350c125",
      "resource_name": "resource_name",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "01049549-82cd-4b2b-9733-ddb94350c125"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
