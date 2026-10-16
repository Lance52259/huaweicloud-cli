# ShowVulAffectedStatics

统计受影响服务器和漏洞数量。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/statistics/affected`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**:
    类别，默认为host
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机
    - container：容器
    - serverless：serverless场景
    
    **默认取值**:
    host
  --cluster_id
    optional    string    query    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --container_ids
    optional    array<string>    query    **参数解释**:
    容器id集合
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值1000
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
  --host_ids
    optional    array<string>    query    **参数解释**:
    主机id集合
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值1000
    **默认取值**:
    不涉及
  --is_container
    optional    boolean    query    **参数解释**:
    是否是容器场景
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是容器场景
    - false：不是容器场景
    **默认取值**:
    false
  --select_type
    optional    string    query    **参数解释**:
    选择全部漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - all_vul：选择全部漏洞
    - all_host：选择全部主机漏洞
    
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    漏洞类型，当前select_type为all_vul此字段为必选
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
    - cluster_vul：集群漏洞
    
    **默认取值**:
    不涉及
  --vul_ids
    optional    array<string>    query    **参数解释**:
    漏洞id集合
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值1000
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowVulAffectedStatics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowVulAffectedStatics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "cluster_id": "value",
    "container_ids": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "host_ids": [
      "value1"
    ],
    "is_container": true,
    "select_type": "value",
    "type": "value",
    "vul_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud HSS ShowVulAffectedStatics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vul_num
    integer    **参数解释**:
    影响的漏洞数量(按漏洞编号计算)
    **取值范围**:
    最小值0，最大值2147483647
  host_num
    integer    **参数解释**:
    影响主机数量
    **取值范围**:
    最小值0，最大值2147483647
  image_num
    integer    **参数解释**:
    影响镜像数量
    **取值范围**:
    最小值0，最大值2147483647
  container_num
    integer    **参数解释**:
    影响容器数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].type
    string    **参数解释**:
    漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
  data_list.[N].vul_num
    integer    **参数解释**:
    该漏洞类型的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  total_vul_num
    integer    **参数解释**:
    影响的总漏洞条数(主机+漏洞 以此维度计算)
    **取值范围**:
    最小值0，最大值2147483647
  extend_tips.[N]
    array<string>    **参数解释**:
    漏洞修复提示
    **取值范围**:
    - cce_kernel_vul_tips：cce内核修复提示信息
    - ubuntu_pro_tips：ubuntu pro的修复提示
  extend_text_tips.[N]
    array<string>    **参数解释**:
    漏洞修复提示文本
    **取值范围**:
    字符长度0-4096位
  disabled_operate_types.operate_type
    string    **参数解释**:
    禁用的操作类型
    **取值范围**:
    - immediate_repair：修复
  disabled_operate_types.reason
    string    **参数解释**:
    禁用原因
    **取值范围**:
    字符长度0-4096位
  cce_vul_num
    integer    **参数解释**:
    CCE漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  basic_host_num
    integer    **参数解释**:
    基础版主机数量
    **取值范围**:
    最小值0，最大值2147483647
  cce_disabled_vul_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-64位
  cce_disabled_vul_list.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度0-64位
  cce_disabled_vul_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256位
  cce_disabled_vul_list.[N].vul_id
    string    **参数解释**:
    漏洞补丁编号
    **取值范围**:
    字符长度0-256
  cce_disabled_vul_list.[N].operation_description
    string    **参数解释**:
    操作提示
    **取值范围**:
    字符长度0-4096
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic_host_num": 1,
  "cce_disabled_vul_list": [
    {
      "host_id": "cb193cfc-671a-4be6-bdcf-e0761d5ab734",
      "host_name": "ecs-yescrypt误删",
      "operation_description": "该软件是cce集群的核心依赖软件，自行升级后可能会导致cce功能异常，请勿自行升级。可以通过升级集群版本到最新版本后，再重置节点解决。如果集群版本已经是最新版本并且重置节点后仍然存在该漏洞，cce将按照华为云漏洞SLO在后续版本修复。漏洞修复策略参考：https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0011.html。",
      "vul_id": "USN-7166-1",
      "vul_name": "USN-7166-1: Linux kernel vulnerabilities"
    },
    {
      "host_id": "cb193cfc-671a-4be6-bdcf-e0761d5ab734",
      "host_name": "ecs-yescrypt误删",
      "operation_description": "该软件是cce集群的核心依赖软件，自行升级后可能会导致cce功能异常，请勿自行升级。可以通过升级集群版本到最新版本后，再重置节点解决。如果集群版本已经是最新版本并且重置节点后仍然存在该漏洞，cce将按照华为云漏洞SLO在后续版本修复。漏洞修复策略参考：https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0011.html。",
      "vul_id": "USN-7179-1",
      "vul_name": "USN-7179-1: Linux kernel vulnerabilities"
    }
  ],
  "cce_vul_num": 2,
  "container_num": 1,
  "data_list": [
    {
      "type": "linux_vul",
      "vul_num": 92
    },
    {
      "type": "windows_vul",
      "vul_num": 0
    },
    {
      "type": "web_cms",
      "vul_num": 0
    },
    {
      "type": "app_vul",
      "vul_num": 0
    },
    {
      "type": "urgent_vul",
      "vul_num": 0
    }
  ],
  "disabled_operate_types": {
    "operate_type": "immediate_repair",
    "reason": "xxx"
  },
  "extend_text_tips": [],
  "extend_tips": [],
  "host_num": 1,
  "image_num": 1,
  "total_vul_num": 92,
  "vul_num": 92
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
