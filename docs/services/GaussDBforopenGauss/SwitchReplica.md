# SwitchReplica

当前只支持分布式独立部署一主一备一日志切换至一主两备形态。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/switch-replica`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --is_auto_pay
    optional    boolean    body    **参数解释**:
    创建包周期实例时可指定，表示是否自动从账户中支付，该字段不影响自动续订的支付方式。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：表示自动从账户中支付。
    - false：表示手动从账户中支付，默认为该支付方式。
    
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss SwitchReplica --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    任务ID。
    **取值范围**:
    不涉及。
  order_id
    string    **参数解释**:
    订单ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "0da624f7-0eec-4e2b-bfef-0685bb5591f6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
