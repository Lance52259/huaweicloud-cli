# ListImageWhiteLists

查询镜像白名单列表，目前仅支持漏洞白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/whitelists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_image_type
    required    string    query    **参数解释**：
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像。
    - registry：仓库镜像。
    
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**：
    白名单类型
    **约束限制**:
    不涉及
    **取值范围**:
    - vulnerability：漏洞白名单。
    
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
  --vul_name
    optional    string    query    **参数解释**：
    漏洞名称（只在查询漏洞白名单时使用）
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  --vul_type
    optional    string    query    **参数解释**：
    漏洞类型（只在查询漏洞白名单时使用）
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞。
    - app_vul：应用漏洞。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageWhiteLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageWhiteLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "limit": 1,
    "offset": 1,
    "type": "value",
    "vul_name": "value",
    "vul_type": "value"
  }
}
```

```bash
hcloud HSS ListImageWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].id
    string    **参数解释**：
    白名单ID
    **取值范围**：
    字符长度0-64位
  data_list.[N].vul_id
    string    **参数解释**：
    漏洞ID（只在查询漏洞白名单时返回）
    **取值范围**：
    字符长度0-256位
  data_list.[N].vul_name
    string    **参数解释**：
    漏洞名称（只在查询漏洞白名单时返回）
    **取值范围**：
    字符长度0-256位
  data_list.[N].vul_type
    string    **参数解释**：
    漏洞类型（只在查询漏洞白名单时返回）
    **取值范围**:
    - linux_vul：linux漏洞。
    - app_vul：应用漏洞。
  data_list.[N].cves.[N].cve_id
    string    **参数解释**:
    CVE ID
    **取值范围**:
    字符长度0-256位
  data_list.[N].cves.[N].cvss
    number    **参数解释**:
    CVE评分
    **取值范围**:
    取值0-10
  data_list.[N].rule_type
    string    白名单规则类型，包含如下：
      -all_images : 白名单应用于全部镜像
      -specific_image_types : 白名单应用于指定镜像类型(仅用于指定仓库镜像类型)
      -specific_images : 白名单应用于指定镜像
  data_list.[N].query_info.image_type
    string    **参数解释**：
    镜像类型（多个类型用逗号间隔）
    **取值范围**：
    - private_image：SWR私有镜像仓库。
    - shared_image：SWR共享镜像仓库。
    - instance_image：SWR企业仓库。
    - harbor：harbor仓库。
    - jfrog：jfrog仓库。
  data_list.[N].image_info.[N].id
    integer    **参数解释**：
    仓库镜像ID
    **取值范围**：
    取值1-9223372036854775807
  data_list.[N].image_info.[N].image_id
    string    **参数解释**：
    本地镜像ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].image_info.[N].image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].description
    string    **参数解释**：
    白名单的描述信息
    **取值范围**：
    字符长度0-1024位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cves": [
        {
          "cve_id": "KYSA-202201-0009",
          "cvss": 7.9
        }
      ],
      "description": "some description",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "image_info": [
        {
          "id": 922337,
          "image_id": "image_id",
          "image_name": "image_name"
        }
      ],
      "query_info": null,
      "rule_type": "specific_images",
      "vul_id": "CESA-2011:1777",
      "vul_name": "EulerOS-SA-2020-1102 Moderate: glibc security update",
      "vul_type": "linux_vul"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
