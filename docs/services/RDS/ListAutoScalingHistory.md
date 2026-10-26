# ListAutoScalingHistory

查询自动变配历史。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/history`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-100
    
    **默认取值**：
    
    10
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及
    
    **默认取值**：
    
    0
  --strategy_type
    optional    string    query    **参数解释**：
    
    查询的变配策略类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FLAVOR_SCALING：规格变配
    - READ_ONLY_SCALING：只读变配
    
    **默认取值**：
    
    FLAVOR_SCALING。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListAutoScalingHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListAutoScalingHistory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "strategy_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListAutoScalingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "created_at": 1788260274459,
      "id": "sgde51b8-714f-4e9d-8460-fa45ee2e10f7",
      "instance_id": "3746f632e5754a77a638f3da07e4c0f6in01",
      "original_value": "rds.mysql.n1.large.4.ha",
      "result": "SUCCESSFUL",
      "scaling_type": "ENLARGE_FLAVOR",
      "target_value": "rds.mysql.n1.xlarge.4.ha"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
