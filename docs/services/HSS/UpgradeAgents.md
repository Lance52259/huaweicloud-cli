# UpgradeAgents

升级Agent。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/host-management/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --operate_all
    required    boolean    body    **参数解释**:
    是否全量升级
    **约束限制**:
    不涉及
    **取值范围**:
    - true: 全量升级，不需要填写host_id_list，按照其余筛选条件筛选符合升级的服务器。
    - false: 非全量升级，需要填写host_id_list，只升级host_id_list中包含的服务器。
    
    **默认取值**:
    false
  --asset_value
    optional    string    body    资产重要性
    **参数解释**：
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
    
    **默认取值**:
    不涉及
  --group_id
    optional    string    body    **参数解释**:
    主机所属服务器组的唯一标识ID
    **取值范围**:
    字符长度0-64位
  --host_id
    optional    string    body    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  --host_id_list.[N]
    optional    array<string>    body    **参数解释**:
    服务器ID列表
    **取值范围**:
    不涉及
  --host_name
    optional    string    body    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  --os_type
    optional    string    body    **参数解释**：
    操作系统类型
    **约束限制**:
    不涉及
    **取值范围**：
    - Linux：Linux系统。
    - Windows：Windows系统。
    
    **默认取值**:
    不涉及
  --policy_group_id
    optional    string    body    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度36-64位
  --private_ip
    optional    string    body    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  --protect_status
    optional    string    body    **参数解释**：
    防护状态
    **约束限制**:
    不涉及
    **取值范围**：
    - closed ：未防护。
    - opened ：防护中。
    
    **默认取值**:
    不涉及
  --public_ip
    optional    string    body    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  --version
    optional    string    body    **参数解释**：
    防护版本
    **约束限制**:
    不涉及
    **取值范围**：
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS UpgradeAgents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpgradeAgents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_value": "value",
    "group_id": "value",
    "host_id": "value",
    "host_id_list": [
      {}
    ],
    "host_name": "value",
    "operate_all": true,
    "os_type": "value",
    "policy_group_id": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "version": "value"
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
hcloud HSS UpgradeAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
