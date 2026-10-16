# RestoreLoadbalancer

从回收站中还原负载均衡器

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/elb/recycle-bin/loadbalancers/{{loadbalancer_id}}/recover`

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
```

## 请求示例

```bash
hcloud ELB RestoreLoadbalancer/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  type
    string    **参数解释**：ELB实例的类型。
    
    **取值范围**：
    - v2：共享型ELB。
    - v3：独享型ELB。
  job_id
    string    **参数解释**：还原负载均衡器的任务ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "062804a2-9e39-4dde-bd9b-271859ee312b",
  "request_id": "841e0da7-5835-4130-9a47-01688f34a154",
  "type": "v3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
