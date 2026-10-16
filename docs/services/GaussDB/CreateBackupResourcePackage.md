# CreateBackupResourcePackage

购买新的包年/包月备份资源包。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups/resource-package`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us
  --charge_info.period_num
    required    integer    body    **参数解释**：
    
    订购时间长度。
    
    **约束限制**：
    
    需要和period_type允许的订购时间长度对应。
    
    **取值范围**：
    
    - "period_type"为"month"时，取值为1~9。
    - "period_type"为"year"时，取值为1~3。
    
    **默认取值**：
    
    不涉及。
  --charge_info.period_type
    required    string    body    **参数解释**：
    
    订购周期类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - month：包月。
    - year：包年。
    
    **默认取值**：
    
    不涉及。
  --num
    required    integer    body    **参数解释**：
    
    备份资源包数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-10。
    
    **默认取值**：
    
    不涉及。
  --spec_code
    required    string    body    **参数解释**：
    
    备份资源包规格码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    备份资源包规格码可根据[查询备份资源包规格](https://support.huaweicloud.com/api-taurusdb/ShowBackupResourcePackageFlavors.html)接口获取。
    
    **默认取值**：
    
    不涉及。
  --charge_info.is_auto_pay
    optional    boolean    body    **参数解释**：
    
    是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：自动支付。
    - false：手动支付。
    
    **默认取值**：
    
    false。
  --charge_info.is_auto_renew
    optional    boolean    body    **参数解释**：
    
    是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：自动续订。
    - false：不自动续订。
    
    **默认取值**：
    
    false。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateBackupResourcePackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateBackupResourcePackage --skeleton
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
    "num": 1,
    "spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateBackupResourcePackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    **参数解释**：
    
    创建备份资源包订单ID。
    
    **取值范围**：
    
    不涉及。
  spec_code
    string    **参数解释**：
    
    备份资源包规格码。
    
    **取值范围**：
    
    不涉及。
  num
    integer    **参数解释**：
    
    备份资源包数量。
    
    **取值范围**：
    
    1-10。
  period_type
    string    **参数解释**：
    
    订购周期类型。
    
    **取值范围**：
    
    - month：包月。
    - year：包年。
  period_num
    integer    **参数解释**：
    
    订购时间长度。
    
    **取值范围**：
    
    - "period_type"为"month"时，取值为1~9。
    - "period_type"为"year"时，取值为1~3。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
