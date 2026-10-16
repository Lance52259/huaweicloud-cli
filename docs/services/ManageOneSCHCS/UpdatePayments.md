# UpdatePayments

运营管理员提交充值信息，充值金额可为正值或者负值。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/metering/v3.0/prepayment/payments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --accountId
    required    string    body    账户ID
  --accountName
    required    string    body    账户名称
  --value
    required    string    body    充值金额，取值范围为-999999999.999999到999999999.999999
  --description
    optional    string    body    描述信息
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdatePayments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdatePayments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accountId": "value",
    "accountName": "value",
    "description": "value",
    "value": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdatePayments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
