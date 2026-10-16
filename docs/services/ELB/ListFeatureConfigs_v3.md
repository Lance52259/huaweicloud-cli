# ListFeatureConfigs

查询当前租户ELB服务的特性配置。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/feature/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --feature
    optional    string    query    **参数解释**：特性名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ListFeatureConfigs/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configs.[N].id
    string    **参数解释**：配置的ID。
    
    **取值范围**：不涉及
  configs.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：不涉及
  configs.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：不涉及
  configs.[N].service
    string    **参数解释**：所属服务，固定ELB。
    
    **取值范围**：不涉及
  configs.[N].tenant_id
    string    **参数解释**：租户ID，含义同project_id。
    
    **取值范围**：不涉及
  configs.[N].feature
    string    **参数解释**：特性名称。
    
    **取值范围**：不涉及
  configs.[N].switch
    boolean    **参数解释**：特性配置启用开关，表示当前配置是否生效。
    
    **取值范围**：
    - true：特性配置已生效。
    - false: 特性配置未生效。
  configs.[N].type
    string    **参数解释**：特性配置值(value字段)的类型。
    
    **取值范围**：
    - VARCHAR：字符串
    - INT：整型
    - BOOL：布尔型
    - LIST：列表
  configs.[N].value
    string    **参数解释**：特性配置值。如开关类型的特性配置取值true/false，表示特性开启关闭；配额类型的特性配置取值整数，表示限制配额。
    
    **取值范围**：不涉及
  configs.[N].description
    string    **参数解释**：特性配置描述。
    
    **取值范围**：不涉及
  configs.[N].caller
    string    **参数解释**：配置创建者。
    
    **取值范围**：不涉及
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "caller": "unknown",
      "created_at": "2024-05-16T12:54:54Z",
      "description": "",
      "feature": "feature.gates.batch_create_v2_loadbalancers_amount",
      "id": "1911170d-27b0-4609-9ccd-f67fc3359092",
      "service": "ELB",
      "switch": true,
      "tenant_id": "0c1503d710984bad92306faea3654dfd",
      "type": "INT",
      "updated_at": "2024-05-16T12:54:54Z",
      "value": "10"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "1911170d-27b0-4609-9ccd-f67fc3359092"
  },
  "request_id": "7d7874c9-9296-4337-bd97-93d69619f38e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
