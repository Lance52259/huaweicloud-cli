# CreateBackupResourcePackage

购买新的包年/包月备份资源包。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups/resource-package`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateBackupResourcePackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateBackupResourcePackage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateBackupResourcePackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  num
    integer    **参数解释**：
    
    备份资源包数量。
    
    **取值范围**：
    
    1-10。
  order_id
    string    **参数解释**：
    
    创建备份资源包订单ID。
    
    **取值范围**：
    
    不涉及。
  period_num
    integer    **参数解释**：
    
    订购时间长度。
    
    **取值范围**：
    
    - "period_type"为"month"时，取值为1~9。
    - "period_type"为"year"时，取值为1~3。
  period_type
    string    **参数解释**：
    
    订购周期类型。
    
    **取值范围**：
    
    - month：包月。
    - year：包年。
  spec_code
    string    **参数解释**：
    
    备份资源包规格码。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "num": 1,
  "order_id": "CS26032015513W796",
  "period_num": 1,
  "period_type": "year",
  "spec_code": "gaussdb.mysql.backup.pkg.1tb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
