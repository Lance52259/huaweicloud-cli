# CreateGroupRmsResourceRelation

创建分组资源关联。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/group-resource-relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cmdb_resource_id_list.[N]
    required    array<string>    body    **参数解释：**
    CloudCMDB分配的RMS资源uuid列表。
    **取值范围：**
    不涉及。
  --group_id
    required    string    body    **参数解释：**
    CloudCMDB分配的分组uuid。
    **取值范围：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC CreateGroupRmsResourceRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateGroupRmsResourceRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cmdb_resource_id_list": [
      {}
    ],
    "group_id": "value"
  }
}
```

```bash
hcloud COC CreateGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "687e0526705dd42025d328d8"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
