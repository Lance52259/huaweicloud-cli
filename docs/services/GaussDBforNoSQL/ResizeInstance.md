# ResizeInstance

变更实例的规格。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --resize.target_spec_code
    required    string    body    变更至新规格的资源规格编码。获取方法请参见查询数据库规格中响应参数“flavors.spec_code”的值。
  --is_auto_pay
    optional    string    body    创建包周期实例时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    - 对于降低规格场景，该字段无效。
    - 对于扩大规格场景：
      - true，表示自动从账户中支付。
      - false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ResizeInstance --cli-profile=profileName --project_id=value --instance_id=value --resize.target_spec_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID，仅按需实例时会返回该参数。
  order_id
    string    订单ID，仅创建包年包月实例时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
