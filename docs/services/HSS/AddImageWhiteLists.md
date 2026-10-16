# AddImageWhiteLists

新增镜像白名单，目前仅支持漏洞白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/whitelists`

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
  --rule_type
    required    string    body    **参数解释**：
    白名单规则类型
    **约束限制**:
    不涉及
    **取值范围**:
    - all_images：白名单应用于全部镜像。
    - specific_image_types：白名单应用于指定镜像类型(仅用于指定仓库镜像类型)。
    - specific_images：白名单应用于指定镜像。
    
    **默认取值**:
    不涉及
  --description
    optional    string    body    白名单的描述信息
  --image_info.[N].id
    optional    integer    body    **参数解释**：
    仓库镜像id
    **约束限制**：
    不涉及
    **取值范围**：
    最小值1，最大值9223372036854775807
    **默认取值**：
    不涉及
  --image_info.[N].image_id
    optional    string    body    **参数解释**：
    本地镜像id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --image_info.[N].image_name
    optional    string    body    **参数解释**：
    镜像名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --image_info.[N].image_type
    optional    string    body    **参数解释**：
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local_image：本地镜像。
    - private_image：私有镜像仓库。
    - shared_image：共享镜像仓库。
    - instance_image：企业仓库。
    - harbor: harbor仓库。
    - jfrog : jfrog仓库。
    
    **默认取值**:
    不涉及
  --query_info.image_type
    optional    string    body    **参数解释**：
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：私有镜像仓库。
    - shared_image：共享镜像仓库。
    - instance_image：企业仓库。
    - harbor: harbor仓库。
    - jfrog : jfrog仓库。
    
    **默认取值**:
    不涉及
  --vul_ids.[N]
    optional    array<string>    body    漏洞id
  --vul_type
    optional    string    body    **参数解释**：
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

1. 执行 `hcloud HSS AddImageWhiteLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddImageWhiteLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "image_info": [
      {
        "id": 1,
        "image_id": "value",
        "image_name": "value",
        "image_type": "value"
      }
    ],
    "query_info": {
      "image_type": "value"
    },
    "rule_type": "value",
    "vul_ids": [
      {}
    ],
    "vul_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS AddImageWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
