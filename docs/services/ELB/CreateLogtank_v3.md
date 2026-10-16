# CreateLogtank

创建云日志。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --logtank.loadbalancer_id
    required    string    body    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --logtank.log_group_id
    required    string    body    **参数解释**：日志组别id，其他（非ELB）服务提供。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --logtank.log_topic_id
    required    string    body    **参数解释**：日志订阅主题id，其他（非ELB）服务提供。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB CreateLogtank/v3 --cli-profile=profileName --project_id=value --logtank.loadbalancer_id=value --logtank.log_group_id=value --logtank.log_topic_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  logtank.id
    string    **参数解释**：云日志ID。
    
    **取值范围**：不涉及
  logtank.project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  logtank.loadbalancer_id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  logtank.log_group_id
    string    **参数解释**：云日志分组ID。
    
    **取值范围**：不涉及
  logtank.log_topic_id
    string    **参数解释**：云日志主题ID。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "logtank": {
    "id": "603e507f-3e18-498b-9460-01a3b6c28fc5",
    "loadbalancer_id": "47ecc304-3f1a-4cc6-9c1c-72add483b9ce",
    "log_group_id": "7733882e-f7fa-4fb0-a460-0605c48a2280",
    "log_topic_id": "5b9b8370-a1fc-4c59-a509-483a673c8a94",
    "project_id": "060576798a80d5762fafc01a9b5eedc7"
  },
  "request_id": "c5aea69b657295bef71cd05da2959206"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
