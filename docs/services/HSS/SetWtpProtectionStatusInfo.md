# SetWtpProtectionStatusInfo

开启关闭网页防篡改防护。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/webtamper/static/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --host_id_list.[N]
    required    array<string>    body    **参数解释**:
    需要开启或关闭防护的服务器ID列表。
    **约束限制** :
    开启防护时，需要使用 ListWtpProtectHost 接口查询网页防篡改主机防护状态列表信息，在 ListWtpProtectHost 接口的响应体中，protect_status 等于 closed 且 agent_status 等于 online 的 host_id 是符合开启防护的服务器ID。
    **取值范围**:
    最少1条，最多20000条
    **默认取值** :
    不涉及
  --status
    required    boolean    body    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    - True ：开启防护，必须填写charging_mode。
    - False ：关闭防护，无需填写charging_mode。
    
    **默认取值**:
    False
  --charging_mode
    optional    string    body    **参数解释**:
    计费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle: 包年/包月，可填写resource_id。
    - on_demand: 按需计费，无需填写resource_id。
    
    **默认取值**:
    on_demand
  --resource_id
    optional    string    body    **参数解释**:
    资源ID，即网页防篡改配额的配额ID，当charging_mode选择packet_cycle时可填写该字段，表示使用一个指定配额，也可不填写该字段，表示随机选择符合的配额。
    **约束限制** :
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值** :
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS SetWtpProtectionStatusInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS SetWtpProtectionStatusInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_mode": "value",
    "host_id_list": [
      {}
    ],
    "resource_id": "value",
    "status": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS SetWtpProtectionStatusInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
