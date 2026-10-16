# ListResourcesByTags

查询资源实例列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/{{resource_type}}/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型
  --limit
    optional    integer    query    查询记录数
  --offset
    optional    integer    query    索引位置偏移量
  --matches.[N].key
    optional    string    body    键
  --matches.[N].value
    optional    string    body    值
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].values.[N]
    optional    array<string>    body    Values
  --without_any_tag
    optional    boolean    body    是否不包含任意一个标签
```

## 请求示例

1. 执行 `hcloud DLI ListResourcesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListResourcesByTags --skeleton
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
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DLI ListResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "17c618c7-0c10-404b-88a7-75d777bcc3d9",
      "resource_name": "sql_ylb0530",
      "tags": null
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
