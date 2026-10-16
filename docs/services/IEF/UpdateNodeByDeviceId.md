# UpdateNodeByDeviceId

该API用于更新终端设备的边缘节点。功能与更新边缘节点的终端设备相同，推荐使用更新边缘节点的终端设备。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/edgemgr/devices/{{device_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --device_id
    required    string    path    设备ID
  --nodes.added.comment
    optional    string    body    终端设备和节点关系的描述，最大长度64，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --nodes.added.node_ids.[N]
    optional    array<string>    body    节点ID列表，一个设备只可以被绑定于一个边缘节点。
  --nodes.added.relation
    optional    string    body    终端设备和节点关系的名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --nodes.removed.[N]
    optional    array<string>    body    要解绑的终端设备ID
```

## 请求示例

1. 执行 `hcloud IEF UpdateNodeByDeviceId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF UpdateNodeByDeviceId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nodes": {
      "added": {
        "comment": "value",
        "node_ids": [
          {}
        ],
        "relation": "value"
      },
      "removed": [
        {}
      ]
    }
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IEF UpdateNodeByDeviceId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_nodes.added.relation
    string    终端设备和节点关系的名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  update_nodes.added.comment
    string    终端设备和节点关系的描述，最大长度64，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  update_nodes.added.node_ids.[N]
    array<string>    节点ID列表，一个设备只可以被绑定于一个边缘节点。
  update_nodes.removed.[N]
    array<string>    要解绑的终端设备ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "update_nodes": {
    "added": {
      "comment": "hello world",
      "node_ids": [
        "592ede18-d030-4cc1-afb8-34ac1bae47f6"
      ],
      "relation": "abcd"
    },
    "removed": []
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
