# ListOrganizationTree

查询账号组织。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/setting/account/organization-tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    **参数解释**:
    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-2048位
    **默认取值**:
    不涉及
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
  --is_refresh
    optional    boolean    query    **参数解释**:
    控制是否忽略本地缓存，强制从组织服务同步最新的组织树信息；
    **约束限制**:
    无特殊约束，按需选择是否强制同步；
    **取值范围**:
    true（强制同步）、false（使用本地缓存，默认）
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS ListOrganizationTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListOrganizationTree --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "is_refresh": true
  }
}
```

```bash
hcloud HSS ListOrganizationTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].parent_id
    string    **参数解释**
    当前组织节点的父节点唯一标识ID，用于标识组织树层级关系（根节点父ID通常为“0”或空）；
    **取值范围**
    字符长度1-64位，符合平台组织节点ID命名规范
  data_list.[N].id
    string    **参数解释**
    组织树节点的唯一标识ID，用于唯一确定某个组织节点；
    **取值范围**
    字符长度1-64位，符合平台组织节点ID命名规范（如UUID或数字组合）
  data_list.[N].urn
    string    **参数解释**
    组织节点的统一资源名称（URN），用于跨服务唯一标识组织资源；
    **取值范围**
    字符长度1-256位，格式为organizations::{management_account_id}:xxxxx:{org_id}/xxxxxxxx，符合平台URN命名规范
  data_list.[N].name
    string    **参数解释**
    组织节点的名称（可能是组织单元名称或账号名称，与org_type对应）；
    **取值范围**
    字符长度1-64位，支持字母、数字、连字符、下划线及中文，不能以特殊字符开头或结尾
  data_list.[N].org_type
    string    **参数解释**:
    节点（组织单元或账号）的类型；
    **取值范围**:
    unit（组织单元）、account（账号）
  data_list.[N].delegated
    boolean    **参数解释**:
    标识组织节点（组织单元或账号）是否已完成授权；
    **取值范围**:
    true（已授权，无需重复授权）、false（未授权，需完成授权后使用）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "delegated": true,
      "id": "6a321faa6e6c4a18b5bf19dd954377b5",
      "name": "scc_test",
      "org_type": "account",
      "parent_id": "r-32rp34usb1n12d2sdk2cv2w7igod0lud",
      "urn": "organizations::6e5b687e10224a18af014e5d81bf9b3c:account:o-jbg8sokerqszi0zdo6vvaulwdsenonxz/6a321faa6e6c4a18b5bf19dd954377b5"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
