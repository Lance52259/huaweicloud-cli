# ShowIpGroupRelatedListeners

查询IP地址组关联的监听器列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}/related-listeners`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ipgroup_id
    required    string    path    **参数解释**：IP地址组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowIpGroupRelatedListeners/v3 --cli-profile=profileName --project_id=value --ipgroup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "listeners": [
    {
      "id": "10000000-0000-0000-0000-000000000001"
    },
    {
      "id": "10000000-0000-0000-0000-000000000002"
    },
    {
      "id": "10000000-0000-0000-0000-000000000003"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
