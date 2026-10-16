# CountTagFabricWorkspaces

查询资源实例数量

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/fabric-workspace/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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

1. 执行 `hcloud DataArtsFabric CountTagFabricWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CountTagFabricWorkspaces --skeleton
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
  }
}
```

```bash
hcloud DataArtsFabric CountTagFabricWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
