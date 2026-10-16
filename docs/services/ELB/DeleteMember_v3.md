# DeleteMember

删除后端服务器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/elb/pools/{{pool_id}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --member_id
    required    string    path    **参数解释**：后端服务器ID。member ID可以通过[查询后端服务器列表](ListMembers.xml)获取。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  --pool_id
    required    string    path    **参数解释**：后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB DeleteMember/v3 --cli-profile=profileName --project_id=value --member_id=value --pool_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
