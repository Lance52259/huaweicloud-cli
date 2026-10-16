# DeleteLoadBalancerCascade

删除负载均衡器且级联删除其下子资源（删除负载均衡器及其绑定的监听器、后端服务器等一系列资源）。以及根据需要删除或解绑后端服务器组和LB关联的EIP。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/delete-cascade`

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
  --loadbalancer.public_ip
    optional    boolean    body    **参数解释**：删除负载均衡器后是否删除关联的公网IP。
    
    **约束限制**：不涉及        
    
    **取值范围**：
    - true：删除关联的EIP。
    - false：仅解绑关联的EIP，不删除。
    
    **默认取值**：false
  --loadbalancer.unbounded_pool
    optional    boolean    body    **参数解释**：是否删除关联的后端服务器组。
    
    **约束限制**：
    - 共享型负载均衡器仅支持传参为true。
    [- 若开启多挂特性，且后端服务器组关联了多个LB，则无论传入何值，都不会删除后端服务器组。](tag: hws,hws_hk)
    
    **取值范围**：
    - true：删除该后端服务器组。
    - false：仅解绑后端服务器组，不删除。
    
    **默认取值**：true
```

## 请求示例

```bash
hcloud ELB DeleteLoadBalancerCascade/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
