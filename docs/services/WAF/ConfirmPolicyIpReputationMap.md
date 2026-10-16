# ConfirmPolicyIpReputationMap

查询威胁情报控制防护选项的详细信息

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/tag/ip-reputation/map`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释：**
    防护选项的详细信息的类型，当前仅支持“idc”。
    **约束限制：**
    不涉及
    **取值范围：**
    - idc
    **默认取值：**
    不涉及
  --lang
    optional    string    query    **参数解释：**
    语言类型
    **约束限制：**
    不涉及
    **取值范围：**
    - cn 中文
    - en 英文
    **默认取值：**
    cn
```

## 请求示例

```bash
hcloud WAF ConfirmPolicyIpReputationMap --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ip_reputation_map.idc.[N]
    array<string>    **参数解释：**
    威胁情报控制的内容类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.Dr.Peng
    string    **参数解释：**
    鹏博士，一家提供互联网数据中心、云计算等服务的企业
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.Google
    string    **参数解释：**
    谷歌公司，全球知名的科技企业，提供搜索引擎、云计算等服务
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.Tencent
    string    **参数解释：**
    腾讯，中国知名的互联网企业，提供社交、游戏、金融等服务
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.MeiTuan
    string    **参数解释：**
    美团网，中国领先的生活服务电子商务平台
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.Microsoft
    string    **参数解释：**
    微软公司，全球知名的科技企业，提供操作系统、办公软件等服务
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.AliCloud
    string    **参数解释：**
    阿里云，阿里巴巴集团旗下的云计算品牌
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.Amazon
    string    **参数解释：**
    亚马逊，全球知名的电子商务和云计算企业
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.VNET
    string    **参数解释：**
    世纪互联，中国领先的电信中立互联网基础设施服务提供商
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.HW
    string    **参数解释：**
    华为，全球知名的通信技术企业
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ip_reputation_map": {
    "idc": [
      "Dr.Peng",
      "Google",
      "Tencent",
      "MeiTuan",
      "AliCloud",
      "Microsoft",
      "Amazon",
      "HW",
      "VNET"
    ]
  },
  "locale": {
    "AliCloud": "阿里云",
    "Amazon": "亚马逊",
    "Dr.Peng": "鹏博士",
    "Google": "谷歌公司",
    "HW": "华为",
    "MeiTuan": "美团网",
    "Microsoft": "微软公司",
    "Tencent": "腾讯",
    "VNET": "世纪互联"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
