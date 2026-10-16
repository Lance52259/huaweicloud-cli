# ListDomainSets

查询域名组列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain-sets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --object_id
    required    string    query    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得
    **约束限制**：
    type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    不涉及
    **取值范围**：
    大于等于0
    **默认取值**：
    0
  --config_status
    optional    integer    query    **参数解释**：
    配置状态
    **约束限制**：
    不涉及
    **取值范围**：
    - -1：未配置态
    - 0：配置失败
    - 1：配置成功
    - 2：配置中
    - 3：正常
    - 4：配置异常
    **默认取值**：
    不涉及
  --domain_set_type
    optional    integer    query    **参数解释**：
    域名组类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：应用域名组
    - 1：网络域名组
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
  --key_word
    optional    string    query    **参数解释**：
    关键字，可使用域名组名称或描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListDomainSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListDomainSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "config_status": 1,
    "domain_set_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud CFW ListDomainSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **取值范围**：
    大于等于0
  data.total
    integer    **参数解释**：
    域名组总数
    **取值范围**：
    大于等于0
  data.records.[N].set_id
    string    **参数解释**：
    域名组id
    **取值范围**：
    不涉及
  data.records.[N].name
    string    **参数解释**：
    域名组名称
    **取值范围**：
    不涉及
  data.records.[N].description
    string    **参数解释**：
    域名组描述
    **取值范围**：
    不涉及
  data.records.[N].ref_count
    integer    **参数解释**：
    域名组被规则引用次数
    **取值范围**：
    不涉及
  data.records.[N].domain_set_type
    integer    **参数解释**：
    域名组类型
    **取值范围**：
    - 0：应用域名组
    - 1：网络域名组
  data.records.[N].config_status
    integer    **参数解释**：
    配置状态
    **取值范围**：
    - -1：未配置态
    - 0：配置失败
    - 1：配置成功
    - 2：配置中
    - 3：正常
    - 4：配置异常
  data.records.[N].rules.[N].id
    string    规则ID
  data.records.[N].rules.[N].name
    string    规则名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "config_status": 3,
        "description": "",
        "domain_set_type": 0,
        "name": "ccdd",
        "ref_count": 0,
        "rules": [],
        "set_id": "e43db369-a863-45ed-8850-58d6b571b1ab"
      }
    ],
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
