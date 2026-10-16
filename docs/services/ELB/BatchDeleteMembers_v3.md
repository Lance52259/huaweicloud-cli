# BatchDeleteMembers

在指定pool下批量删除后端服务器。一次最多添加200个。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/pools/{{pool_id}}/members/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    **参数解释**：后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --members.[N].address
    optional    string    body    **参数解释**：后端服务器IP地址。
    
    **约束限制**：
    - address和protocol_port必须同时传入。
    - 不能同时传入ID字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --members.[N].id
    optional    string    body    **参数解释**：需要删除的后端服务器ID。
    
    **约束限制**：
    - 若传入id则不能传其他参数，否则报错。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  --members.[N].protocol_port
    optional    integer    body    **参数解释**：后端服务器端口。
    
    **约束限制**：
    - address和protocol_port必须同时传入。
    - 不能同时传入ID字段。
    - 可以传0，用于删除端口透传pool下的member。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB BatchDeleteMembers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchDeleteMembers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "members": [
      {
        "address": "value",
        "id": "value",
        "protocol_port": 1
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchDeleteMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  members.[N].ret_status
    string    **参数解释**：当前后端服务器删除结果状态。
    
    **取值范围**：
    - successful：删除成功。
    - not found：member不存在。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "id": "141a8dea-b3f9-4fed-a1e2-30678f53de0b",
      "ret_status": "not found"
    },
    {
      "id": "14d0a82b-fcc2-4ce8-aac8-96d86a7973e4",
      "ret_status": "successful"
    }
  ],
  "request_id": "db97a1d3c5ee386729dc00e4df1d5708"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
