# CreateColdVolume

‘创建冷数据存储’

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/cold-volume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --size
    required    integer    body    创建的冷数据存储大小，最小申请规格为500GB，最大申请规格为100000GB。单位：GB
  --is_auto_pay
    optional    string    body    创建包年包月实例的冷数据存储时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL CreateColdVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID。
  order_id
    string    订单ID，仅创建包年包月实例的冷数据存储时返回该参数
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
