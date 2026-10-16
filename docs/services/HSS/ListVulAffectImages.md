# ListVulAffectImages

查看受漏洞影响的镜像列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像
    - registry：仓库镜像
    - cicd：CI/CD镜像
    - cluster：集群镜像
    
    **默认取值**:
    不涉及
  --is_handled
    required    boolean    query    **参数解释**:
    查询已处理/未处理的镜像
    **约束限制**:
    不涉及
    **取值范围**:
    - true：查询已处理的镜像
    - false：查询未处理的镜像
    
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - app_vul：应用漏洞
    - linux_vul：系统漏洞
    
    **默认取值**:
    不涉及
  --vul_id
    required    string    query    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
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
  --image_id
    optional    string    query    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
  --registry_name
    optional    string    query    **参数解释**:
    镜像仓名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --registry_type
    optional    string    query    **参数解释**:
    镜像仓类型
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --repair_necessity
    optional    string    query    **参数解释**:
    危险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：严重
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    漏洞对应镜像的处理状态
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulAffectImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulAffectImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "is_handled": true,
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value",
    "repair_necessity": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulAffectImages --cli-profile=profileName --cli-jsonInput=request.json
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
    取值0-2147483647
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-256位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-512位
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞id
    **取值范围**:
    字符长度0-256位
  data_list.[N].repair_necessity
    string    **参数解释**:
    危险程度
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：严重
  data_list.[N].container_num
    integer    **参数解释**:
    关联容器数
    **取值范围**:
    取值0-2147483547
  data_list.[N].image_digest
    string    **参数解释**:
    镜像标识
    **取值范围**:
    字符长度0-256位
  data_list.[N].image_version
    string    **参数解释**:
    镜像版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].agent_id
    string    **参数解释**:
    Agent ID
    **取值范围**:
    字符长度0-128位
  data_list.[N].status
    string    **参数解释**:
    漏洞当前状态
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
  data_list.[N].first_scan_time
    string    **参数解释**:
    首次扫描时间（时间戳，单位为毫秒）
    **取值范围**:
    字符长度0-32位
  data_list.[N].latest_scan_time
    string    **参数解释**:
    最近扫描时间（时间戳，单位为毫秒）
    **取值范围**:
    字符长度0-32位
  data_list.[N].image_type
    string    **参数解释**:
    镜像类型
    **取值范围**:
    - local_image：本地镜像
    - registry：仓库镜像
    - cicd：CI/CD镜像
  data_list.[N].image_size
    string    **参数解释**:
    镜像大小
    **取值范围**:
    字符长度0-128位
  data_list.[N].organization
    string    **参数解释**:
    所属组织
    **取值范围**:
    字符长度0-256位
  data_list.[N].registry_type
    string    **参数解释**:
    镜像仓类型
    **取值范围**:
    - Harbor：harbor
    - Jfrog：jfrog
    - SwrPrivate：swr私有
    - SwrShared：swr共享
    - SwrEnterprise：swr企业
    - Other：其他仓库
  data_list.[N].registry_name
    string    **参数解释**:
    仓库名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].is_multi_arch
    string    **参数解释**:
    是否为多架构
    **取值范围**:
    - true：是多架构
    - false：不是多架构
  data_list.[N].cluster_id
    string    **参数解释**:
    集群ID
    **取值范围**:
    字符长度0-128位
  data_list.[N].cluster_name
    string    **参数解释**:
    集群名称
    **取值范围**:
    字符长度0-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "9e74293xxxxxx94e3d0869d03989xxxxxxb27a6cbc201d9xxxxx5296xxxxxxxx",
      "container_num": 1,
      "first_scan_time": "1754563675226",
      "image_digest": "sha256:d5cfb6xxxxa9c1xxxx2d7a6bf326f7xxxx8b0910986xxxx89b446150xxxxb969",
      "image_id": "77eaxxxx-50xx-4xxa-9cxx-c2012bxxxxb2",
      "image_name": "swr.cn-north-4.myhuaweicloud.com/hss_container_org/hostguard",
      "image_size": "420717590",
      "image_type": "local_image",
      "image_version": "3.2.20",
      "latest_scan_time": "1754894967975",
      "organization": "hss_container_org",
      "registry_name": "Swr-private",
      "registry_type": "SwrPrivate",
      "repair_necessity": "Critical",
      "status": "vul_status_unfix",
      "vul_id": "EulerOS-SA-2023-3326"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
