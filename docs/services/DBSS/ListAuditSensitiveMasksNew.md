# ListAuditSensitiveMasksNew

查询隐私数据脱敏规则

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{instance_id}}/sensitive/mask/rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于1000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
```

## 请求示例

```bash
hcloud DBSS ListAuditSensitiveMasksNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    规则ID
  rules.[N].name
    string    规则名称
  rules.[N].type
    string    规则类型
    - BUILD_IN：系统内置
    - USER_DEFINE：自定义
  rules.[N].regex
    string    规则正则表达式
  rules.[N].mask_value
    string    替换值
  rules.[N].status
    string    规则状态
    - ON：启用
    - OFF：禁用
  rules.[N].operate_time
    string    操作时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "id": "n34W2ngBo47GiyUSKOVl",
      "mask_value": "###",
      "name": "Passport NO.",
      "operate_time": "2030-01-01 00:00:06",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "nn4W2ngBo47GiyUSKOVP",
      "mask_value": "###",
      "name": "Military officer card NO.",
      "operate_time": "2030-01-01 00:00:05",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "nX4W2ngBo47GiyUSKOU9",
      "mask_value": "###",
      "name": "Ethnicity",
      "operate_time": "2030-01-01 00:00:04",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "mn4W2ngBo47GiyUSKOUO",
      "mask_value": "###",
      "name": "GPS Information",
      "operate_time": "2030-01-01 00:00:01",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    }
  ],
  "total": 6
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
