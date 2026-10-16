# CreateComputes

添加计算资源

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/computes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --charge_mode
    required    string    body    计费模式，postPaid=按需计费，prePaid=包周期计费。
  --spec_code
    required    string    body    资源规格，从规格列表查询获取。
  --stride_num
    required    integer    body    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  --type
    required    string    body    资源类型，包括RAY资源，取值范围RAY，默认值RAY
  --charge_info.is_auto_pay
    optional    boolean    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。true：为自动支付。false：为手动支付，默认该方式。
  --charge_info.is_auto_renew
    optional    boolean    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，表示是否自动续订，续订时会自动支付。 按月订购时续订周期默认为1个月，按年订购时续订周期默认为1年，续订周期可自定义修改。true：为自动续订。false：为不自动续订，默认该方式。
  --charge_info.period_num
    optional    integer    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，指定订购的时间。取值范围：当period_type为month时，取值为1~9。当period_type为year时，取值为1~3。当传入浮点型时，会自动截取为整型。
  --charge_info.period_type
    optional    string    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，订购周期类型。取值范围：MONTH：包月；YEAR：包年。
```

## 请求示例

1. 执行 `hcloud DataArtsFabric CreateComputes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateComputes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_info": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "charge_mode": "value",
    "spec_code": "value",
    "stride_num": 1,
    "type": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsFabric CreateComputes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
