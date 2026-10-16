# ListRegions

查看region列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/regions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud CFW ListRegions --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].region_id
    string    **参数解释**：
    区域ID，用于明确规则引用地域，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
    **取值范围**：
    不涉及
  data.[N].description_cn
    string    **参数解释**：
    区域中文描述，仅当区域为中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取
    **取值范围**：
    不涉及
  data.[N].description_en
    string    **参数解释**：
    区域英文描述，仅当区域为非中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取。
    **取值范围**：
    不涉及
  data.[N].region_type
    integer    **参数解释**：
    区域类型
    **取值范围**：
    - 0：国家
    - 1：省份
    - 2：大洲
  data.[N].superior_region_id
    string    **参数解释**：
    上级区域ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "description_cn": "卢旺达",
      "description_en": "Rwanda",
      "region_id": "RW",
      "region_type": 0,
      "superior_region_id": "AF"
    },
    {
      "description_cn": "索马里",
      "description_en": "Somalia",
      "region_id": "SO",
      "region_type": 0,
      "superior_region_id": "AF"
    },
    {
      "description_cn": "也门",
      "description_en": "Yemen",
      "region_id": "YE",
      "region_type": 0,
      "superior_region_id": "AS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
