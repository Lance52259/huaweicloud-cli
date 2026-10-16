# DeleteGroupRmsResourceRelation

解绑分组资源关联。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`DELETE /v1/group-resource-relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id_list
    required    array<string>    query    **参数解释：**
    分组id列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    用户所选的资源所在的分组id组成的list。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC DeleteGroupRmsResourceRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC DeleteGroupRmsResourceRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud COC DeleteGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
