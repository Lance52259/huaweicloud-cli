# BatchUpdatePoliciesPriority

批量更新转发策略的优先级。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/l7policies/batch-update-priority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policies.[N].id
    optional    string    body    **参数解释**：待更新的l7policy的ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policies.[N].priority
    optional    integer    body    **参数解释**：转发策略的优先级。数字越小表示优先级越高。
    
    **约束限制**：
    - 同一个监听器下不同转发策略之间不允许重复的优先级数值。 
    - 当关联的监听器的高级转发策略功能（enhance_l7policy_enable）开启后才会生效，未开启传入该字段会报错。
    - 当关联的监听器的高级转发策略功能（enhance_l7policy_enable）未开启，按原有policy的排序逻辑，自动排序。不同域名优先级独立。相同域名下，按path的compare_type排序，精确>前缀>正则，匹配类型相同时，path的长度越长优先级越高。若policy下只有域名rule，没有路径rule，默认path为前缀匹配/。
    [- 共享型负载均衡器下的转发策略不支持该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **取值范围**：
    - 当action为REDIRECT_TO_LISTENER时，支持指定为0-10000。
    - 其它action取值，支持指定为1-10000。
    
    **默认取值**：
    - 若关联的监听器的高级转发策略功能（enhance_l7policy_enable）未开启，且不传入该字段，则新创建的转发策略的优先级的值为1。
    - 当action为REDIRECT_TO_LISTENER时，则新创建的转发策略的优先级的值为0。
    - 其它action取值，新创建的转发策略的优先级的值为同一监听器下已有转发策略的优先级的最大值+1。
      + 若监听器下没有转发策略，则新建的转发策略的优先级为1。
      + 若当前已有转发策略的优先级的最大值是10000，则新创建的转发策略会因超出取值范围10000而失败。此时可通过传入指定priority，或调整原有policy的优先级来避免错误。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
```

## 请求示例

```bash
hcloud ELB BatchUpdatePoliciesPriority/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "e5c07525-1470-47b6-9b0c-567527a036aa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
