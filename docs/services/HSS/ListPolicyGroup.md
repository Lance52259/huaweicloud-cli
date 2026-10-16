# ListPolicyGroup

查询策略组列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/policy/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --container_mode
    optional    boolean    query    **参数解释**:
    是否只查询容器版策略组
    **约束限制**:
    不涉及
    **取值范围**:
    - true: 只查询容器版策略组。注：当limit传参为200时，仅返回容器版策略组。
    - false: 查询全部策略组。注：当limit传参为200时，仅返回旗舰版策略组。
    
    **默认取值**:
    false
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
  --group_id
    optional    string    query    **参数解释**:
    策略组ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --group_name
    optional    string    query    **参数解释**:
    策略组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPolicyGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_mode": true,
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].group_name
    string    **参数解释**:
    策略组名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].group_id
    string    **参数解释**:
    策略组ID
    **取值范围**:
    字符长度1-256位
  data_list.[N].description
    string    **参数解释**:
    策略组描述
    **取值范围**:
    字符长度0-64位
  data_list.[N].host_num
    integer    **参数解释**:
    关联服务器数
    **取值范围**:
    取值0-1000000
  data_list.[N].default_group
    boolean    **参数解释**:
    是否是默认策略组
    **取值范围**:
    - true: 是默认策略组。
    - false: 不是默认策略组。
  data_list.[N].deletable
    boolean    **参数解释**:
    是否可以删除，只有default_group为false且host_num为0时可以删除
    **取值范围**:
    - true: 可以删除。
    - false: 不可以删除。
  data_list.[N].support_os
    string    **参数解释**:
    支持的操作系统
    **取值范围**:
    - Linux: 支持Linux操作系统。
    - Windows: 支持Windows操作系统。
  data_list.[N].support_version
    string    **参数解释**:
    支持的版本
    **取值范围**:
    - hss.version.advanced: 专业版。
    - hss.version.enterprise: 企业版。
    - hss.version.premium: 旗舰版。
    - hss.version.wtp: 网页防篡改版。
    - hss.version.container.enterprise: 容器版。
  data_list.[N].protect_mode
    string    **参数解释**:
    防护模式
    **取值范围**:
    - high_detection: 高检出模式。
    - equalization: 均衡模式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "default_group": true,
      "deletable": false,
      "description": "container policy group for linux",
      "group_id": "c831f177-226d-4b91-be0f-bcf98d04ef5d",
      "group_name": "tenant_linux_container_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.container.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "enterprise policy group for windows",
      "group_id": "1ff54b90-1b3e-42a9-a1da-9883a83385ce",
      "group_name": "tenant_windows_enterprise_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Windows",
      "support_version": "hss.version.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "enterprise policy group for linux",
      "group_id": "1069bcc0-c806-4ccd-a35d-f1f7456805e9",
      "group_name": "tenant_linux_enterprise_default_policy_group ",
      "host_num": 1,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "premium policy group for windows",
      "group_id": "11216d24-9e91-4a05-9212-c4c1d646ee79",
      "group_name": "tenant_windows_premium_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Windows",
      "support_version": "hss.version.premium"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "premium policy group for linux",
      "group_id": "e6e1228a-7bb4-424f-a42b-755162234da7",
      "group_name": "tenant_linux_premium_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.premium"
    }
  ],
  "total_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
