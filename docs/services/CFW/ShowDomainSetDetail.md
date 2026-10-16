# ShowDomainSetDetail

查看域名组详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain-set/{{domain_set_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_set_id
    required    string    path    **参数解释**：
    域名组ID，可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获取
    **约束限制**：
    URL域名组无法解析
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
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
hcloud CFW ShowDomainSetDetail --cli-profile=profileName --project_id=value --domain_set_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.set_id
    string    **参数解释**：
    域名组id
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    域名组名称
    **取值范围**：
    不涉及
  data.description
    string    **参数解释**：
    域名组描述
    **取值范围**：
    不涉及
  data.ref_count
    integer    **参数解释**：
    域名组被规则引用次数
    **取值范围**：
    不涉及
  data.domain_set_type
    integer    **参数解释**：
    域名组类型
    **取值范围**：
    - 0：应用域名组
    - 1：网络域名组
  data.config_status
    integer    **参数解释**：
    配置状态
    **取值范围**：
    - -1：未配置态
    - 0：配置失败
    - 1：配置成功
    - 2：配置中
    - 3：正常
    - 4：配置异常
  data.rules.[N].id
    string    规则ID
  data.rules.[N].name
    string    规则名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "config_status": 3,
    "domain_set_type": 0,
    "name": "应用组2",
    "set_id": "7891eb51-009a-4e4e-ab15-e4290d9360b2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
