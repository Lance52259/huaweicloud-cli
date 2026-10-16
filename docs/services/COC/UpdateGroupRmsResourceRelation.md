# UpdateGroupRmsResourceRelation

转移资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/group-resource-relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    body    **参数解释：**
    分组id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及
  --id_list.[N]
    required    array<string>    body    **参数解释：**
    资源关联uuid列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud COC UpdateGroupRmsResourceRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateGroupRmsResourceRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group_id": "value",
    "id_list": [
      {}
    ]
  }
}
```

```bash
hcloud COC UpdateGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的分组资源id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "687df406705dd42025d32667"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
