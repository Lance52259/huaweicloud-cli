# CreateAlgorithmVersionToGallery

创建发布算法资产接口用于在算法管理中创建并发布新的算法资产。
该接口适用于以下场景：当用户开发完成新的算法并希望将其发布为可复用的算法资产时，可以通过此接口创建并发布算法资产。使用该接口的前提条件是用户已登录且具有创建和发布算法资产的权限。创建发布操作完成后，系统将生成新的算法资产，并将其添加到算法资产列表中，用户可以通过算法ID进行管理和调用。若用户无权限操作、算法资产信息不完整或已存在相同名称的算法资产，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/gallery-algorithm-publication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm.id
    optional    string    body    **参数解释**：算法id。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --content_id
    optional    string    body    **参数解释**：资产id。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --content_info.desc
    optional    string    body    **参数解释**：描述。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --content_info.version_num
    optional    string    body    **参数解释**：版本数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateAlgorithmVersionToGallery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateAlgorithmVersionToGallery --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "algorithm": {
      "id": "value"
    },
    "content_id": "value",
    "content_info": {
      "desc": "value",
      "version_num": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateAlgorithmVersionToGallery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  content_id
    string    **参数解释**：资产id。
    **取值范围**：不涉及。
  version_id
    string    **参数解释**：版本号id。
    **取值范围**：不涉及。
  version_num
    string    **参数解释**：版本数量。
    **取值范围**：不涉及。
  content_uri
    string    **参数解释**：资产uri地址。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "content_id": "86c3cceb-8693-434c-853a-2a610c49xxxx",
  "content_uri": "",
  "version_id": "version-003",
  "version_num": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
