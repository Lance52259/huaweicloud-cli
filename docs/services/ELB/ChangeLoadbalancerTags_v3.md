# ChangeLoadbalancerTags

批量添加或删除指定负载均衡器标签。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --action
    required    string    body    **参数解释**：操作类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - create：创建标签。
    - delete：删除标签。
  --tags.[N].key
    required    string    body    **参数解释**：标签的键。
    
    **约束限制**：不能传入空值。
    
    **取值范围**：最大长度36个unicode字符。 不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
    
    **默认取值**：不涉及
  --tags.[N].value
    required    string    body    **参数解释**：标签的值，可以传入空字符串，表示任何值。
    
    **约束限制**：注意删除标签也需要同时传入标签键值。
    
    **取值范围**：最大长度255个unicode字符。 不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ChangeLoadbalancerTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
