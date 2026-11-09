# ChangeLoadbalancerTags

批量添加或删除指定负载均衡器标签。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ELB ChangeLoadbalancerTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
